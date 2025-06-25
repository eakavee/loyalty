package repositories

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/utils"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/oolio-group/dynago"
	"github.com/oolio-group/dynago/pagination"
)

type MemberRepository struct {
}

var instance *MemberRepository

func GetMemberRepository() *MemberRepository {
	if instance == nil {
		instance = &MemberRepository{}
	}
	return instance
}

func (r MemberRepository) GetMemberByIdIncludeDeleted(ctx context.Context, orgId string, id string) (*models.Member, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", id))
	var out models.Member
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	return &out, nil
}

func (r MemberRepository) GetMemberById(ctx context.Context, orgId string, id string) (*models.Member, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", id))
	var out models.Member
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found || (out.IsDeleted != nil && *out.IsDeleted) {
		return nil, err
	}

	return &out, nil
}

func (r MemberRepository) GetMemberBalance(ctx context.Context, memberId string) (*models.Balance, error) {
	pk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId))
	sk := dynago.StringValue(fmt.Sprintf("balance#%s", memberId))
	var out models.Balance
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	return &out, nil
}

func (MemberRepository) BulkGetMemberBalances(ctx context.Context, memberIds []string) ([]models.Balance, error) {
	var out []models.Balance
	input := make([]dynago.AttributeRecord, len(memberIds))
	for i, memberId := range memberIds {
		input[i] = dynago.AttributeRecord{
			"pk": dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
			"sk": dynago.StringValue(fmt.Sprintf("balance#%s", memberId)),
		}
	}
	err := db.BatchGetItems(ctx, input, &out)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (MemberRepository) BulkGetMembers(ctx context.Context, orgId string, memberIds []string) ([]models.Member, error) {
	var out []models.Member
	input := make([]dynago.AttributeRecord, len(memberIds))
	for i, memberId := range memberIds {
		input[i] = dynago.AttributeRecord{
			"pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
			"sk": dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		}
	}
	err := db.BatchGetItems(ctx, input, &out)
	if err != nil {
		return nil, err
	}

	var filteredMembers = make([]models.Member, 0, len(out))

	for _, member := range out {
		if member.IsDeleted == nil || !*member.IsDeleted {
			filteredMembers = append(filteredMembers, member)
		}
	}

	return filteredMembers, nil
}

func (r MemberRepository) CreateMember(ctx context.Context, orgId string, input inputs.CreateCustomerInput) (*models.Member, error) {
	id := uuid.New()
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", id.String()))
	now := time.Now().UnixMilli()

	code := strings.Trim(input.Code, " ")
	if len(code) == 0 {
		// generate code if not provided
		code = GenerateUniqueCode()
	}

	member := &models.Member{
		ID:               id.String(),
		FirstName:        input.FirstName,
		LastName:         input.LastName,
		DOB:              input.DOB,
		Email:            strings.ToLower(input.Email),
		Phone:            models.PhoneNumber(input.Phone).Format().ToString(), // Remove 0 but keep space. Eg: +61 42xx
		Code:             code,
		EnrolledThrough:  input.EnrolledThrough,
		ExternalId:       input.ExternalId,
		PreferredAddress: input.PreferredAddress,

		Status:    constants.ACTIVE,
		CreatedAt: now,
		UpdatedAt: now,
		Enrolled:  false,
	}
	member.Searchable = getSearchableString(*member)

	if input.Enrolled != nil && *input.Enrolled {
		member.Enrolled = true
		member.EnrolledAt = &now
	}

	if input.Metadata != nil {
		member.Metadata = *input.Metadata
	}

	// indices for looking up by member ID, email, or phone no across orgs
	gs3sk := fmt.Sprintf("loyaltymember#%d", now)
	indices := models.BaseModel{
		// look up by member ID
		Gs3pk: &sk.Value,
		Gs3sk: &gs3sk,
	}
	if len(input.Email) > 0 {
		// look up by email
		gs1pk := fmt.Sprintf("email#%s", strings.ToLower(input.Email))
		indices.Gs1pk = &gs1pk
		indices.Gs1sk = &sk.Value
	}
	if len(input.Phone) > 0 {
		// look up by phone no
		gs2pk := fmt.Sprintf("phoneno#%s", models.PhoneNumber(input.Phone).Normalize().ToString())
		indices.Gs2pk = &gs2pk
		indices.Gs2sk = &sk.Value
	}

	gs4pk := fmt.Sprintf("org#%s#code#%s", orgId, strings.ToLower(code))
	gs4sk := fmt.Sprintf("loyaltymember#%s", gs3sk)

	indices.Gs4pk = &gs4pk
	indices.Gs4sk = &gs4sk

	member.BaseModel = indices

	if err := db.PutItem(ctx, pk, sk, member); err != nil {
		return nil, err
	}

	return member, nil
}

func GenerateUniqueCode() string {
	seed := time.Now().UnixNano()
	source := rand.NewSource(seed)
	generator := rand.New(source)
	max := 9999999999 // maximum length of 10 digits
	code := generator.Intn(max)
	// sample format: LY0041234122
	return fmt.Sprintf("LY%010d", code)
}

// return a searchable string to use with DynamoDB "contains" operator
func getSearchableString(member models.Member) string {
	// join together an all lowered searchable string
	return strings.Join([]string{
		strings.ReplaceAll(fmt.Sprintf("%s%s", strings.ToLower(member.FirstName), strings.ToLower(member.LastName)), " ", ""), //firstname lastname
		strings.ReplaceAll(fmt.Sprintf("%s%s", strings.ToLower(member.LastName), strings.ToLower(member.FirstName)), " ", ""), //lastname firstname
		strings.ToLower(member.Email),                              // email
		strings.ReplaceAll(strings.ToLower(member.Phone), " ", ""), // phone
		strings.ReplaceAll(strings.ToLower(member.Code), " ", ""),  // bar code
		strings.ToLower(member.ExternalId),                         // external Id
	}, " ")
}

func (r MemberRepository) CreateNewBalance(ctx context.Context, memberId string) (*models.Balance, error) {
	pk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId))
	sk := dynago.StringValue(fmt.Sprintf("balance#%s", memberId))

	balance := &models.Balance{
		MemberId:         memberId,
		AvailableBalance: 0,
		LifeTimeBalance:  0,
	}

	if err := db.PutItem(ctx, pk, sk, balance); err != nil {
		return nil, err
	}

	return balance, nil
}

func (r MemberRepository) ExistByEmailOrPhoneOrCode(ctx context.Context, orgId string, email string, phone string, code string, exceptIds ...string) (*models.Member, error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":gs1pk":     dynago.StringValue(fmt.Sprintf("email#%s", strings.ToLower(email))),
		":gs2pk":     dynago.StringValue(fmt.Sprintf("phoneno#%s", models.PhoneNumber(phone).Normalize().ToString())),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "gs1pk = :gs1pk OR gs2pk = :gs2pk"
	if len(code) > 0 {
		filter = fmt.Sprintf("%s OR code = :code", filter)
		values[":code"] = dynago.StringValue(code)
	}
	if len(exceptIds) > 0 {
		// add exception if provided (ID not in [])
		exceptionFilters := make([]string, len(exceptIds))
		for idx, val := range exceptIds {
			values[fmt.Sprintf(":exception%d", idx)] = dynago.StringValue(val)
			exceptionFilters[idx] = fmt.Sprintf("id <> :exception%d", idx)
		}
		filter = fmt.Sprintf("(%s) AND (%s)", filter, strings.Join(exceptionFilters, " AND "))
	}
	// append isDeleted afterward to make sure they dont overlap
	filter = fmt.Sprintf("(isDeleted <> :isDeleted) AND (%s)", filter)
	var out []models.Member
	if _, err := db.Query(ctx, condition, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	if len(out) > 0 {
		return &out[0], nil
	}

	return nil, nil
}

func (r MemberRepository) GetAllMembers(ctx context.Context, orgId string) ([]models.Member, error) {
	conditions := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted"
	var out []models.Member
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return out, nil
}

func (r MemberRepository) GetMemberList(ctx context.Context, orgId string, cursor string, limit int32, group string) (*models.CursorPage[models.Member], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}
	type MemberListCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}
	var out []models.Member
	filter := "isDeleted <> :isDeleted"
	if strings.ToLower(group) == constants.LOYALTY {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled = :enrolled", filter)
	} else if strings.ToLower(group) == constants.REGULAR {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled <> :enrolled", filter)
	}
	opts := []dynago.QueryOptions{
		dynago.WithLimit(limit),
		dynago.WithFilter(filter),
	}
	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[MemberListCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}
	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[MemberListCursor](nextCursor)
	result := &models.CursorPage[models.Member]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}

func (r MemberRepository) GetMemberListWithBirthday(ctx context.Context, orgId string, cursor string, limit int32, group string) (*models.CursorPage[models.Member], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
		":nullval":   &types.AttributeValueMemberNULL{Value: true},
	}
	type MemberListCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}
	var out []models.Member
	filter := "isDeleted <> :isDeleted AND dob <> :nullval"
	if strings.ToLower(group) == constants.LOYALTY {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled = :enrolled", filter)
	} else if strings.ToLower(group) == constants.REGULAR {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled <> :enrolled", filter)
	}
	opts := []dynago.QueryOptions{
		dynago.WithLimit(limit),
		dynago.WithFilter(filter),
	}
	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[MemberListCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}
	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[MemberListCursor](nextCursor)
	result := &models.CursorPage[models.Member]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}

func (r MemberRepository) SearchMember(ctx context.Context, orgId string, query string, cursor string, limit int32, group string, enrollmentSource string, marketingSubscribe string, memberIds []string) (*models.CursorPage[models.Member], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}

	filter := "isDeleted <> :isDeleted"

	// Add search query filter if provided
	if query != "" {
		values[":searchable"] = dynago.StringValue(strings.ToLower(strings.ReplaceAll(query, " ", "")))
		filter = fmt.Sprintf("%s AND contains(searchable, :searchable)", filter)
	}

	// Standard DynamoDB cursor for normal pagination
	type DynamoDBCursor struct {
		Pk         string `dynamodbav:"pk,omitempty"`
		Sk         string `dynamodbav:"sk,omitempty"`
		Searchable string `dynamodbav:"searchable,omitempty"`
	}

	// Custom cursor for member ID filtering
	type MemberIDCursor struct {
		Pk          string `json:"pk,omitempty"`
		Sk          string `json:"sk,omitempty"`
		Searchable  string `json:"searchable,omitempty"`
		GroupCursor int    `json:"gc,omitempty"`
	}

	var out []models.Member

	// Group filter (existing)
	if strings.ToLower(group) == constants.LOYALTY {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled = :enrolled", filter)
	} else if strings.ToLower(group) == constants.REGULAR {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled <> :enrolled", filter)
	}

	if enrollmentSource != "" && enrollmentSource != "undefined" && enrollmentSource != "null" {
		mappedSource := utils.MapEnrollmentSource(enrollmentSource)
		values[":enrollmentSource"] = dynago.StringValue(mappedSource)
		filter = fmt.Sprintf("%s AND enrolledThrough = :enrollmentSource", filter)
	}

	if marketingSubscribe != "" && marketingSubscribe != "undefined" && marketingSubscribe != "null" {
		if marketingSubscribe == "true" {
			values[":marketingSubscribe"] = dynago.BoolValue(true)
			filter = fmt.Sprintf("%s AND preferences.marketingEmails = :marketingSubscribe", filter)
		} else if marketingSubscribe == "false" {
			values[":marketingSubscribe"] = dynago.BoolValue(false)
			filter = fmt.Sprintf("%s AND preferences.marketingEmails = :marketingSubscribe", filter)
		}
	}

	// Handle member ID filtering case
	if len(memberIds) > 0 {
		// Create a map for O(1) lookups
		memberIdMap := make(map[string]bool)
		for _, id := range memberIds {
			memberIdMap[id] = true
		}

		var groupCursor int = 0

		// Parse the existing cursor if present and we're filtering by member IDs
		if cursor != "" {
			cursorBytes, decodeErr := base64.StdEncoding.DecodeString(cursor)
			if decodeErr != nil {
				return nil, fmt.Errorf("invalid cursor format: %w", decodeErr)
			}

			var decodedCursor MemberIDCursor
			jsonErr := json.Unmarshal(cursorBytes, &decodedCursor)
			if jsonErr != nil {
				return nil, fmt.Errorf("invalid cursor data: %w", jsonErr)
			}

			groupCursor = decodedCursor.GroupCursor
		}

		// Fetch more items to ensure we have enough after filtering by member IDs
		opts := []dynago.QueryOptions{
			dynago.WithFilter(filter),
			dynago.WithLimit(limit * 3), // Fetch more to account for filtering
		}

		_, err := db.Query(ctx, condition, values, &out, opts...)
		if err != nil {
			return nil, err
		}

		// Filter results by member ID membership
		var allMembers []models.Member
		for _, member := range out {
			if memberIdMap[member.ID] {
				allMembers = append(allMembers, member)
			}
		}

		// Apply custom pagination based on group cursor
		var resultMembers []models.Member
		remainingItems := int(limit)

		if groupCursor < len(allMembers) {
			endIndex := groupCursor + remainingItems
			if endIndex > len(allMembers) {
				endIndex = len(allMembers)
			}
			resultMembers = allMembers[groupCursor:endIndex]
		}

		// Create the next cursor
		var encodedCursor string
		if groupCursor+int(limit) < len(allMembers) {
			newCursor := MemberIDCursor{
				Pk:          fmt.Sprintf("org#%s", orgId),
				Sk:          "loyaltymember#",
				GroupCursor: groupCursor + len(resultMembers),
			}

			// Marshal to JSON
			jsonData, jsonErr := json.Marshal(newCursor)
			if jsonErr != nil {
				return nil, fmt.Errorf("failed to marshal cursor: %w", jsonErr)
			}

			// Encode as base64
			encodedCursor = base64.StdEncoding.EncodeToString(jsonData)
		}

		// Return paginated results
		result := &models.CursorPage[models.Member]{
			NextCursor: encodedCursor,
			Limit:      limit,
			Items:      resultMembers,
		}

		return result, nil
	}

	// Standard search without member ID filtering - use DynamoDB cursor
	opts := []dynago.QueryOptions{
		dynago.WithFilter(filter),
		dynago.WithLimit(limit),
	}

	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[DynamoDBCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[DynamoDBCursor](nextCursor)
	result := &models.CursorPage[models.Member]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}

func (r MemberRepository) GetMemberByEmail(ctx context.Context, orgId string, email string) (*models.Member, error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":gs1pk":     dynago.StringValue(fmt.Sprintf("email#%s", strings.ToLower(email))),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "gs1pk = :gs1pk AND isDeleted <> :isDeleted"

	var out []models.Member
	if _, err := db.Query(ctx, condition, values, &out,
		dynago.WithFilter(filter),
	); err != nil {
		return nil, fmt.Errorf("error querying member by email: %w", err)
	}

	if len(out) > 0 {
		return &out[0], nil
	}

	return nil, nil
}

func (r MemberRepository) UpdateMember(ctx context.Context, member *models.Member, input inputs.UpdateCustomerInput) (*models.Member, error) {
	if input.FirstName != nil {
		member.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		member.LastName = *input.LastName
	}
	if input.Email != nil {
		email := strings.ToLower(*input.Email)
		member.Email = email
		gs1pk := fmt.Sprintf("email#%s", strings.ToLower(*input.Email))
		member.Gs1pk = &gs1pk
		member.Gs1sk = &member.Sk
	}
	if input.Phone != nil {
		member.Phone = models.PhoneNumber(*input.Phone).Format().ToString() // Remove 0 but keep space. Eg: +61 42xx
		gs2pk := fmt.Sprintf("phoneno#%s", models.PhoneNumber(*input.Phone).Normalize().ToString())
		member.Gs2pk = &gs2pk
		member.Gs2sk = &member.Sk
	}
	if input.Code != nil {
		member.Code = *input.Code
	}
	if input.ExternalId != nil {
		member.ExternalId = *input.ExternalId
	}
	if input.DOB != nil {
		member.DOB = input.DOB
	}
	if input.PreferredAddress != nil {
		member.PreferredAddress = input.PreferredAddress
	}
	if input.Preferences != nil {
		member.Preferences = input.Preferences
	}
	if input.Metadata != nil {
		member.Metadata = *input.Metadata
	}

	if input.Enrolled != nil {
		member.Enrolled = *input.Enrolled
	}

	now := time.Now().UnixMilli()
	// update searchable on data change
	member.Searchable = getSearchableString(*member)
	member.UpdatedAt = now

	pk := dynago.StringValue(member.Pk)
	sk := dynago.StringValue(member.Sk)
	//Remove sorting keys when email or phone is set to empty strings
	if len(member.Email) == 0 {
		member.Gs1pk = nil
		member.Gs1sk = nil
	}
	if len(member.Phone) == 0 {
		member.Gs2pk = nil
		member.Gs2sk = nil
	}
	if err := db.PutItem(ctx, pk, sk, member); err != nil {
		return nil, err
	}

	return member, nil
}

func (r MemberRepository) DeactivateMember(ctx context.Context, member *models.Member, enabled bool) (*models.Member, error) {
	if enabled {
		member.Status = constants.ACTIVE
	} else {
		member.Status = constants.INACTIVE
	}
	member.UpdatedAt = time.Now().UnixMilli()

	pk := dynago.StringValue(member.Pk)
	sk := dynago.StringValue(member.Sk)
	if err := db.PutItem(ctx, pk, sk, member); err != nil {
		return nil, err
	}

	return member, nil
}

func (r MemberRepository) GetMemberBySingleId(ctx context.Context, memberId string) (*models.Member, error) {
	conditions := "gs3pk = :gs3pk AND begins_with(gs3sk, :gs3sk)"
	values := map[string]dynago.Attribute{
		":gs3pk": dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		":gs3sk": dynago.StringValue("loyaltymember#"),
	}
	var out []models.Member

	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithIndex("gsi3"), dynago.WithLimit(1)); err != nil || len(out) == 0 {
		return nil, err
	}

	result := &out[0]
	return result, nil
}

func (r MemberRepository) IncreaseMemberBalance(ctx context.Context, memberId string, points int32) (*models.Balance, error) {
	balance, err := r.GetMemberBalance(ctx, memberId)
	if err != nil {
		return nil, err
	}

	balance.AvailableBalance += points
	if points > 0 {
		// increase only (positive value)
		balance.LifeTimeBalance += points
	}

	pk := dynago.StringValue(balance.Pk)
	sk := dynago.StringValue(balance.Sk)
	if err := db.PutItem(ctx, pk, sk, balance); err != nil {
		return nil, err
	}

	return balance, nil
}

func (r MemberRepository) UpdateMemberBalance(ctx context.Context, balance *models.Balance) (*models.Balance, error) {
	pk := dynago.StringValue(balance.Pk)
	sk := dynago.StringValue(balance.Sk)
	if err := db.PutItem(ctx, pk, sk, balance); err != nil {
		return nil, err
	}

	return balance, nil
}

func (r MemberRepository) DeleteMember(ctx context.Context, member models.Member) error {
	isDeleted := true
	member.IsDeleted = &isDeleted

	pk := dynago.StringValue(member.Pk)
	sk := dynago.StringValue(member.Sk)
	if err := db.PutItem(ctx, pk, sk, member); err != nil {
		return err
	}

	return nil
}

func (r MemberRepository) EnrolMember(ctx context.Context, member *models.Member, input inputs.EnrollCustomerInput) (*models.Member, error) {
	pk := dynago.StringValue(member.Pk)
	sk := dynago.StringValue(member.Sk)

	member.Enrolled = input.Enrolled

	if input.Enrolled {
		now := time.Now().UnixMilli()
		member.EnrolledAt = &now
		member.EnrolledThrough = input.EnrolledThrough
		if len(strings.Trim(member.Code, " ")) == 0 {
			member.Code = GenerateUniqueCode()
		}
	}

	if err := db.PutItem(ctx, pk, sk, member); err != nil {
		return nil, err
	}

	return member, nil
}

func (MemberRepository) GetMemberByCode(ctx context.Context, orgId string, code string) (*models.Member, error) {
	// Query condition should use the GSI keys since you're querying gsi4
	condition := "gs4pk = :gs4pk AND begins_with(gs4sk,:gs4sk)"
	values := map[string]dynago.Attribute{
		":gs4pk":     dynago.StringValue(fmt.Sprintf("org#%s#code#%s", orgId, code)),
		":gs4sk":     dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}
	// Filter to exclude deleted items
	filter := "isDeleted <> :isDeleted"

	var out []models.Member
	if _, err := db.Query(ctx, condition, values, &out,
		dynago.WithIndex("gsi4"),
		dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		return &out[0], nil
	}
	return nil, nil
}

func (MemberRepository) GetMemberByPhoneOrEmail(ctx context.Context, orgId string, phone string, email string) (*models.Member, error) {
	// first try looking up by phone using GSI2
	if strings.TrimSpace(phone) != "" {
		phoneCondition := "gs2pk = :gs2pk AND begins_with(gs2sk,:gs2sk)"
		phoneValues := map[string]dynago.Attribute{
			":gs2pk":     dynago.StringValue(fmt.Sprintf("phoneno#%s", models.PhoneNumber(phone).Normalize().ToString())),
			":gs2sk":     dynago.StringValue("loyaltymember#"),
			":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
			":isDeleted": dynago.BoolValue(true),
		}

		phoneFilterCondition := "pk = :pk AND isDeleted <> :isDeleted"

		var out []models.Member
		if _, err := db.Query(ctx, phoneCondition, phoneValues, &out,
			dynago.WithIndex("gsi2"),
			dynago.WithFilter(phoneFilterCondition)); err != nil {
			return nil, err
		}

		if len(out) > 0 {
			return &out[0], nil
		}
	}

	// if not found, try looking up by email no using GSI1
	if strings.TrimSpace(email) != "" {
		emailCondition := "gs1pk = :gs1pk AND begins_with(gs1sk,:gs1sk)"
		emailValues := map[string]dynago.Attribute{
			":gs1pk":     dynago.StringValue(fmt.Sprintf("email#%s", strings.ToLower(email))),
			":gs1sk":     dynago.StringValue("loyaltymember#"),
			":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
			":isDeleted": dynago.BoolValue(true),
		}
		emailFilterCondition := "pk = :pk AND isDeleted <> :isDeleted"

		var out []models.Member
		if _, err := db.Query(ctx, emailCondition, emailValues, &out,
			dynago.WithIndex("gsi1"),
			dynago.WithFilter(emailFilterCondition)); err != nil {
			return nil, err
		}

		if len(out) > 0 {
			return &out[0], nil
		}
	}

	return nil, nil
}

func (r MemberRepository) GetFilteredMembersPage(ctx context.Context, orgId string, customerType string, marketingSubscriber *bool, enrollmentSource *string, cursor string, limit int32) (*models.CursorPage[models.Member], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}

	// Define cursor structure
	type FilteredMembersCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.Member
	filter := "isDeleted <> :isDeleted"

	// Customer Type filter
	if strings.ToLower(customerType) == constants.LOYALTY {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled = :enrolled", filter)
	} else if strings.ToLower(customerType) == constants.REGULAR {
		values[":enrolled"] = dynago.BoolValue(true)
		filter = fmt.Sprintf("%s AND enrolled <> :enrolled", filter)
	}

	// Marketing Subscriber filter
	if marketingSubscriber != nil {
		values[":marketingSubscriber"] = dynago.BoolValue(*marketingSubscriber)
		filter = fmt.Sprintf("%s AND preferences.marketingEmails = :marketingSubscriber", filter)
	}

	// Enrollment Source filter
	if enrollmentSource != nil && *enrollmentSource != "" && *enrollmentSource != "undefined" && *enrollmentSource != "null" {
		mappedSource := utils.MapEnrollmentSource(*enrollmentSource)
		values[":enrollmentSource"] = dynago.StringValue(mappedSource)
		filter = fmt.Sprintf("%s AND enrolledThrough = :enrollmentSource", filter)
	}

	opts := []dynago.QueryOptions{
		dynago.WithFilter(filter),
		dynago.WithLimit(limit),
	}

	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[FilteredMembersCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[FilteredMembersCursor](nextCursor)
	result := &models.CursorPage[models.Member]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}
