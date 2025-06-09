package bepoz

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/domain/pos/bepoz/accounts"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	oomResponse "oolio/loyalty-management-service/models/res"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"regexp"
	"strconv"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

type bepozProvider struct {
}

type bepozAccountInput struct {
	FirstName *string `json:"firstName,omitempty"`
	LastName  *string `json:"lastName,omitempty"`
	AccountID *int    `json:"accountId,omitempty"`
	Email1st  *string `json:"email1st,omitempty"`
	Mobile    *string `json:"mobile,omitempty"`
	GroupID   *string `json:"groupID,omitempty"`
}

const DEFAULT_COUNTRY string = "AU"

func NewProvider() *bepozProvider {
	return &bepozProvider{}
}

func (o bepozProvider) getSettings(orgId string, locationId string) (*oomResponse.PosConnectionSettings, error) {
	loc, err := services.RetrieveLocation(orgId, locationId)
	if err != nil {
		return nil, err
	}

	if loc.POSBrand == oomResponse.BEPOZ_POS {
		if loc.PosConnectionSettings == nil {
			return nil, errors.New("bepoz-config-not-found")
		}

		return loc.PosConnectionSettings, nil
	}

	return nil, errors.New("bepoz-config-not-found")
}

func (o bepozProvider) GetMemberBalance(ctx context.Context, orgId string, locationId string, id string) (*models.Balance, error) {
	slog.Info("                                            calling GetMemberBalance")

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, id)
	if err != nil {
		return nil, err
	}

	if member == nil {
		return nil, errors.New("member not found")
	}

	return o.getBepozBalance(*conf, *member)
}

func (o bepozProvider) GetMemberById(ctx context.Context, orgId string, locationId string, id string) (*models.Member, error) {
	slog.Info("                                            calling GetMemberById")

	// Call primary source to get member by id
	member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, id)
	if err != nil {
		return nil, err
	}

	if member == nil {
		return nil, errors.New("member not found")
	}

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	// if ExternalId empty, need to search
	// if not found, create
	if len(member.ExternalId) == 0 && len(member.Email) > 0 {
		return o.retrieveExternalIdAndUpdateMember(ctx, orgId, locationId, member)
	}

	if len(member.ExternalId) > 0 {
		slog.Info("                                                Member details", slog.Any("member", member))
		if o.isExternalIdPatternValid(member.ExternalId) {
			return o.retrieveExternalIdAndUpdateMember(ctx, orgId, locationId, member)
		}

		// else, get the latest update from here
		out, err := o.getBepozAccountById(*conf, *member)
		if err != nil {
			// Do not block logic flow when bepoz is down or error
			slog.Error("Could not call getBepozAccountById", "error", err)
			return member, nil
		}

		if out == nil {
			return member, nil
		}

		var input inputs.UpdateCustomerInput
		input.Metadata = &out.Metadata
		input.Email = &out.Email
		input.FirstName = &out.FirstName
		input.LastName = &out.LastName
		input.Enrolled = &out.Enrolled

		return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
	}

	return member, nil

}

func (o bepozProvider) ExistByEmailOrPhoneOrCode(ctx context.Context, orgId string, locationId string, email string, phone string, code string, exceptIds ...string) (*models.Member, error) {
	slog.Info("                                            calling ExistByEmailOrPhoneOrCode")
	return repositories.GetMemberRepository().ExistByEmailOrPhoneOrCode(ctx, orgId, email, phone, code, exceptIds...)
}

func (o bepozProvider) CreateMember(ctx context.Context, orgId string, locationId string, input inputs.CreateCustomerInput) (*models.Member, error) {
	slog.Info("                                            calling CreateMember")

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	accFull, err := o.createOrUpdateAccountFull(*conf, input)
	if err != nil {
		// log any kind of error, but still allow them to create loyalty account
		slog.Error("Could not call createOrUpdateAccountFull", "error", err)
		return repositories.GetMemberRepository().CreateMember(ctx, orgId, input)
	} else {
		enrolled := true
		config := conf
		if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
			enrolled = false
		}

		metadata := accFull.MapMetadata()
		newInput := inputs.CreateCustomerInput{
			FirstName:       *accFull.FirstName,
			LastName:        *accFull.LastName,
			Email:           *accFull.Email1st,
			EnrolledThrough: "Online Store",
			ExternalId:      strconv.Itoa(accFull.AccountID),
			Metadata:        &metadata,
		}

		newInput.Enrolled = &enrolled
		newInput.Phone = input.Phone

		return repositories.GetMemberRepository().CreateMember(ctx, orgId, newInput)
	}
}

func (o bepozProvider) CreateNewBalance(ctx context.Context, orgId string, locationId string, memberId string) (*models.Balance, error) {
	slog.Info("                                            calling CreateNewBalance")

	// Call primary source to get member by id
	member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, memberId)
	if err != nil {
		return nil, err
	}

	if member == nil {
		return nil, errors.New("member not found")
	}

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	originalBalance, err := repositories.GetMemberRepository().CreateNewBalance(ctx, memberId)
	if err != nil {
		return nil, err
	}

	if originalBalance == nil {
		return nil, errors.New("balance error")
	}

	if len(member.ExternalId) == 0 {
		return originalBalance, nil
	}

	accountId, _ := strconv.Atoi(member.ExternalId)

	var out models.Balance
	balance, err := o.retrieveAccountBalance(*conf, accountId)
	if err != nil {
		out = models.Balance{
			AvailableBalance: 0,
			LifeTimeBalance:  0,
		}
	}

	out = balance.MapAccountBalance()

	current, err := repositories.GetMemberRepository().GetMemberBalance(ctx, memberId)
	if err != nil {
		return nil, err
	}

	current.AvailableBalance = out.AvailableBalance
	current.LifeTimeBalance = out.LifeTimeBalance

	return repositories.GetMemberRepository().UpdateMemberBalance(ctx, current)
}

func (o bepozProvider) EnrolMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.EnrollCustomerInput) (*models.Member, error) {
	slog.Info("                                            calling EnrolMember")

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	member.Enrolled = input.Enrolled

	groupId := conf.GuestAccountGroupId
	if input.Enrolled {
		groupId = conf.MemberAccountGroupId
	}
	member.Metadata["groupID"] = groupId

	in := transformMemberToBepozInput(*member)
	accountProfile, err := o.updateAccountFull(*conf, in)
	if err != nil {
		return nil, err
	}

	out := accountProfile.MapMember()
	member.Metadata = out.Metadata
	member.ExternalId = out.ExternalId
	member.FirstName = out.FirstName
	member.LastName = out.LastName
	member.Balance = out.Balance

	return repositories.GetMemberRepository().EnrolMember(ctx, member, input)
}

func (o bepozProvider) UpdateMemberBalance(ctx context.Context, orgId string, locationId string, input *models.Balance) (*models.Balance, error) {
	// >> using oolio repo to UpdateMemberBalance
	return repositories.GetMemberRepository().UpdateMemberBalance(ctx, input)
}

// member lookup
func (o bepozProvider) GetMemberByPhoneOrEmail(ctx context.Context, orgId string, locationId string, phone string, email string) (*models.Member, error) {
	slog.Info("                                            calling GetMemberByPhoneOrEmail")

	// search in loyalty db first
	member, err := repositories.GetMemberRepository().GetMemberByPhoneOrEmail(ctx, orgId, phone, email)
	if err != nil {
		return nil, err
	}

	// if not found, return nil
	if member == nil {
		return nil, nil
	}

	return member, nil
}

func (o bepozProvider) UpdateMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.UpdateCustomerInput) (*models.Member, error) {
	slog.Info("                                            calling UpdateMember")
	slog.Info("                                            Member details", slog.Any("member", member))
	slog.Info("                                            Input", slog.Any("input", input))

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	enrolled := true
	if len(member.ExternalId) == 0 {
		var bepozInput inputs.CreateCustomerInput
		bepozInput.FirstName = *input.FirstName
		bepozInput.LastName = *input.LastName

		if input.Email != nil {
			bepozInput.Email = *input.Email
		} else {
			bepozInput.Email = member.Email
		}

		if input.Phone != nil {
			bepozInput.Phone = sanitizePhone(*input.Phone)
		} else {
			bepozInput.Phone = sanitizePhone(member.Phone)
		}

		accFull, err := o.createOrUpdateAccountFull(*conf, bepozInput)
		if err != nil {
			// record error but dont block process
			slog.Error("Could not call createOrUpdateAccountFull", "error", err)

		} else {
			newMember := accFull.MapMember()
			input.Metadata = &newMember.Metadata
			input.ExternalId = &newMember.ExternalId

			config := conf
			if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
				enrolled = false
			}

			input.Enrolled = &enrolled
		}

	} else {
		getGroupID := func() *string {
			if val, ok := member.Metadata["groupID"]; ok {
				return &val
			}
			return nil
		}

		in := bepozAccountInput{
			AccountID: func() *int {
				id, _ := strconv.Atoi(member.ExternalId)
				return &id
			}(),
			GroupID: getGroupID()}

		if input.LastName != nil {
			in.LastName = input.LastName
		} else {
			in.LastName = &member.LastName
		}

		if input.FirstName != nil {
			in.FirstName = input.FirstName
		} else {
			in.FirstName = &member.FirstName
		}

		if input.Email != nil {
			in.Email1st = input.Email
		} else {
			in.Email1st = &member.Email
		}

		if input.Phone != nil {
			sanitizedPhone := sanitizePhone(*input.Phone)
			in.Mobile = &sanitizedPhone
		} else {
			sanitizedPhone := sanitizePhone(member.Phone)
			in.Mobile = &sanitizedPhone
		}

		// update account in bepoz first
		accFull, err := o.updateAccountFull(*conf, in)
		if err != nil {
			slog.Error("Could not call updateAccountFull", "error", err)
		} else {
			newMember := accFull.MapMember()
			input.Metadata = &newMember.Metadata

			config := conf
			if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
				enrolled = false
			}

			input.Enrolled = &enrolled
		}
	}

	// then update in loyaltyDB
	return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
}

func (o bepozProvider) GetProgram(ctx context.Context, orgId string, locationId string) (*models.Program, error) {
	return repositories.GetProgramRepository().GetProgram(ctx, orgId)
}

func (o bepozProvider) GetAvailableRewards(ctx context.Context, orgId string, memberId string, locationId string) (*models.RewardList, error) {
	return nil, nil
}

func (o bepozProvider) getBepozBalance(config oomResponse.PosConnectionSettings, member models.Member) (*models.Balance, error) {
	slog.Info("                                            calling getBepozBalance")

	if len(member.ExternalId) == 0 {
		slog.Error("Could not call getBepozBalance, due to missing externalId")

		out := models.Balance{
			AvailableBalance: 0,
			LifeTimeBalance:  0,
		}
		return &out, nil
	}

	accountId, _ := strconv.Atoi(member.ExternalId)

	balance, err := o.retrieveAccountBalance(config, accountId)
	if err != nil {
		out := models.Balance{
			AvailableBalance: 0,
			LifeTimeBalance:  0,
		}
		return &out, nil
	}

	out := balance.MapAccountBalance()

	return &out, nil
}

/*
Private functions, just available for bepoz-provider only
*/
func (o bepozProvider) getBepozAccountById(config oomResponse.PosConnectionSettings, member models.Member) (*models.Member, error) {
	slog.Info("                                            calling getBepozAccountById")

	// Use ExternalId for accountId
	if len(member.ExternalId) == 0 {
		return nil, errors.New("member not found")
	}

	accountId, _ := strconv.Atoi(member.ExternalId)

	accFull, err := accounts.FullGet(config, accountId)
	if err != nil {
		// return cached member
		return &member, nil
	}

	if (accounts.AccountFull{}) == accFull {
		return nil, errors.New("accountFull unable to retrieve")
	}

	out := accFull.MapMember()

	if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
		out.Enrolled = false
	}

	return &out, nil
}

// Create or Update AccountFull in Bepoz
func (o bepozProvider) createOrUpdateAccountFull(config oomResponse.PosConnectionSettings, input inputs.CreateCustomerInput) (*accounts.AccountFull, error) {
	slog.Info("                                            calling createOrUpdateAccountFull")

	accountProfile, err := o.findAccountFullByPhoneAndEmail(config, input.Phone, input.Email)
	if err != nil {
		return nil, err
	}

	if accountProfile != nil {
		// Update mode
		groupIDPtr := accountProfile.GroupID
		groupIDStr := strconv.Itoa(*groupIDPtr)

		in := bepozAccountInput{
			FirstName: &input.FirstName,
			LastName:  &input.LastName,
			Email1st:  &input.Email,
			Mobile:    &input.Phone,
			AccountID: &accountProfile.AccountID,
			GroupID:   &groupIDStr}

		// update
		accFull, err := o.updateAccountFull(config, in)
		if err != nil {
			return nil, err
		}
		return &accFull, nil
	}

	groupId := config.MemberAccountGroupId
	if input.Enrolled == nil || !*input.Enrolled {
		groupId = config.GuestAccountGroupId
	}

	in := bepozAccountInput{
		FirstName: &input.FirstName,
		LastName:  &input.LastName,
		Email1st:  &input.Email,
		Mobile:    &input.Phone,
		GroupID:   &groupId}

	// if not exist, create account with Guest Config
	acc, err := o.createAccountFull(config, in)
	if err != nil {
		return nil, err
	}

	return &acc, nil
}

func (o bepozProvider) retrieveAccountBalance(config oomResponse.PosConnectionSettings, accountId int) (accounts.AccBalance, error) {
	slog.Info("                                            calling retrieveAccountBalance")

	balance, err := accounts.GetBalance(config, accountId, true)
	if err != nil {
		// Some errors not related to account
		return accounts.AccBalance{}, err
	}

	if (accounts.AccBalance{}) == balance {
		return accounts.AccBalance{}, errors.New("balance unable to retrieve")
	}

	return balance, nil
}

func (o bepozProvider) createAccountFull(config oomResponse.PosConnectionSettings, input bepozAccountInput) (accounts.AccountFull, error) {
	slog.Info("                                            calling createAccountFull")

	phone := sanitizePhone(*input.Mobile)

	var accFull accounts.AccountFull
	accFull.Email1st = input.Email1st
	accFull.FirstName = input.FirstName
	accFull.LastName = input.LastName
	accFull.Mobile = &phone
	accFull.UseGroupSettings = true
	groupId, _ := strconv.Atoi(*input.GroupID)
	accFull.GroupID = &groupId

	// create account with Member Account Group
	accountProfile, err := accounts.Create(config, accFull, "guest")
	if err != nil {
		return accounts.AccountFull{}, err
	}

	return accountProfile, nil
}

func (o bepozProvider) updateAccountFull(config oomResponse.PosConnectionSettings, input bepozAccountInput) (accounts.AccountFull, error) {
	slog.Info("                                            calling updateAccountFull")

	phone := sanitizePhone(*input.Mobile)

	var accFull accounts.AccountFull
	accFull.Email1st = input.Email1st
	accFull.FirstName = input.FirstName
	accFull.LastName = input.LastName
	accFull.Mobile = &phone
	accFull.AccountID = *input.AccountID
	accFull.UseGroupSettings = true
	groupId, _ := strconv.Atoi(*input.GroupID)
	accFull.GroupID = &groupId

	// update and enroll (move guest group to member group)
	accountProfile, err := accounts.Update(config, accFull)
	if err != nil {
		return accounts.AccountFull{}, err
	}

	return accountProfile, nil
}

func (o bepozProvider) findAccountFullByPhoneAndEmail(config oomResponse.PosConnectionSettings, phone string, email string) (*accounts.AccountFull, error) {
	slog.Info("                                            calling findAccountFullByPhoneAndEmail")

	cleanedPhone, nationalFormat, nationalNumber, internationalFormat, err := processPhoneNumber(phone)
	if err != nil {
		return nil, err
	}

	phoneFormats := []string{cleanedPhone, nationalFormat, nationalNumber, internationalFormat}
	arrayOfAccountFull, err := findAccountsByPhoneFormats(config, phoneFormats, email)
	if err != nil {
		return nil, err
	}

	// Additional logic for email-only search
	ap, err := accounts.Get(config, nil, &email)
	if err != nil && err.Error() != "account not found" {
		return nil, err
	}

	if (ap != accounts.AccountFull{}) {
		filtered := map[string]struct{}{
			cleanedPhone:        {},
			nationalFormat:      {},
			nationalNumber:      {},
			internationalFormat: {},
		}

		if _, exists := filtered[*ap.Mobile]; exists {
			arrayOfAccountFull = append(arrayOfAccountFull, ap)
		}
	}

	// Handle results
	switch len(arrayOfAccountFull) {
	case 0:
		return nil, nil
	case 1:
		return &arrayOfAccountFull[0], nil
	default:
		// Check if all ExternalId values are the same
		externalIdSet := make(map[int]struct{})
		for _, ap := range arrayOfAccountFull {
			externalIdSet[ap.AccountID] = struct{}{}
		}

		if len(externalIdSet) == 1 {
			slog.Info("                                     All ExternalId values are the same, picking one.")
			return &arrayOfAccountFull[0], nil
		}

		slog.Info("                                        No matching account found, need to create one.")
		return nil, nil
	}
}

func sanitizePhone(phone string) string {
	re, _ := regexp.Compile(`[^\w]`)
	cleanPhone := re.ReplaceAllString(phone, "")
	return cleanPhone
}

func convertStringToInt(str *string) *int {
	if str == nil {
		return nil
	}
	val, err := strconv.Atoi(*str)
	if err != nil {
		return nil
	}
	return &val
}

func transformMemberToBepozInput(member models.Member) bepozAccountInput {
	getGroupID := func() *string {
		if val, ok := member.Metadata["groupID"]; ok {
			return &val
		}
		return nil
	}

	AccountID := convertStringToInt(&member.ExternalId)
	phone := sanitizePhone(member.Phone)

	return bepozAccountInput{
		FirstName: &member.FirstName,
		LastName:  &member.LastName,
		Email1st:  &member.Email,
		Mobile:    &phone,
		AccountID: AccountID,
		GroupID:   getGroupID(),
	}
}

// Detect and modify phone number using phonenumbers library
func processPhoneNumber(phone string) (string, string, string, string, error) {
	cleanPhone := "+" + sanitizePhone(phone)

	parsedNumber, err := phonenumbers.Parse(phone, DEFAULT_COUNTRY) // Assuming Australia as default region
	if err != nil {
		return "", "", "", "", err
	}

	// Format 1: National format (e.g., 0444444444)
	nationalFormat := sanitizePhone(phonenumbers.Format(parsedNumber, phonenumbers.NATIONAL))

	// Format 2: Remove leading zero from national number (e.g., 444444444)
	nationalNumber := sanitizePhone(phonenumbers.GetNationalSignificantNumber(parsedNumber))

	// Format 3: International format without '+' (e.g., 61444444444)
	internationalFormat := phonenumbers.Format(parsedNumber, phonenumbers.E164)
	internationalFormat = sanitizePhone(strings.TrimPrefix(internationalFormat, "+"))

	return cleanPhone, nationalFormat, nationalNumber, internationalFormat, nil
}

func findAccountsByPhoneFormats(config oomResponse.PosConnectionSettings, phoneFormats []string, email string) ([]accounts.AccountFull, error) {
	slog.Info("                                            calling findAccountsByPhoneFormats")

	arrayOfAccountFull := []accounts.AccountFull{}

	for i, phone := range phoneFormats {
		ap, err := accounts.Get(config, &phone, nil)
		if err != nil && err.Error() != "account not found" {
			return nil, err
		}

		if (ap != accounts.AccountFull{}) {
			slog.Info(fmt.Sprintf("                                        --LOOP-- AccountFull %d", i+1))

			// Use a map to ensure uniqueness
			uniqueAccounts := make(map[int]struct{})
			for _, existing := range arrayOfAccountFull {
				uniqueAccounts[existing.AccountID] = struct{}{}
			}

			if _, exists := uniqueAccounts[ap.AccountID]; !exists {
				if len(email) == 0 {
					arrayOfAccountFull = append(arrayOfAccountFull, ap)
				} else if strings.EqualFold(*ap.Email1st, email) {
					arrayOfAccountFull = append(arrayOfAccountFull, ap)
				}
			}
		}
	}

	return arrayOfAccountFull, nil
}

func (o bepozProvider) retrieveExternalIdAndUpdateMember(ctx context.Context, orgId string, locationId string, member *models.Member) (*models.Member, error) {
	slog.Info("                                            calling retrieveExternalIdAndUpdateMember")

	conf, err := o.getSettings(orgId, locationId)
	if err != nil {
		return nil, err
	}

	cleanedPhone, nationalFormat, nationalNumber, internationalFormat, err := processPhoneNumber(member.Phone)
	if err != nil {
		return nil, err
	}

	phoneFormats := []string{cleanedPhone, nationalFormat, nationalNumber, internationalFormat}
	arrayOfAccountFull, err := findAccountsByPhoneFormats(*conf, phoneFormats, member.Email)
	if err != nil {
		return nil, err
	}

	enrolled := true
	config := conf

	if len(arrayOfAccountFull) == 0 {
		slog.Info("                                            No account detected, need to create one")
		var input inputs.CreateCustomerInput
		input.FirstName = member.FirstName
		input.LastName = member.LastName
		input.Email = member.Email
		input.Phone = member.Phone

		accFull, err := o.createOrUpdateAccountFull(*conf, input)
		if err != nil {
			// Do not block logic flow when bepoz is down or error
			slog.Error("Could not call createOrUpdateAccountFull", "error", err)
			return member, nil
		}

		metadata := accFull.MapMetadata()

		ptrString := func(s string) *string {
			return &s
		}

		if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
			enrolled = false
		}

		newInput := inputs.UpdateCustomerInput{
			FirstName:  accFull.FirstName,
			LastName:   accFull.LastName,
			Email:      accFull.Email1st,
			ExternalId: ptrString(strconv.Itoa(accFull.AccountID)),
			Metadata:   &metadata,
			Enrolled:   &enrolled,
		}

		newInput.Phone = &input.Phone

		return repositories.GetMemberRepository().UpdateMember(ctx, member, newInput)

	} else if len(arrayOfAccountFull) == 1 {
		slog.Info("                                        1 Account detected")
		newMember := arrayOfAccountFull[0].MapMember()

		if fmt.Sprintf("%d", *arrayOfAccountFull[0].GroupID) == config.GuestAccountGroupId {
			enrolled = false
		}

		var input inputs.UpdateCustomerInput
		input.ExternalId = &newMember.ExternalId
		input.Metadata = &newMember.Metadata
		input.Enrolled = &enrolled

		return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
	} else if len(arrayOfAccountFull) > 1 {
		slog.Info("                                         Many accounts detected")

		// Check if all ExternalId values in arrayOfMember are the same
		externalIdSet := make(map[int]struct{})
		for _, ap := range arrayOfAccountFull {
			externalIdSet[ap.AccountID] = struct{}{}
		}

		if len(externalIdSet) == 1 {
			slog.Info("                                        pick any and update")
			newMember := arrayOfAccountFull[0].MapMember()

			if fmt.Sprintf("%d", *arrayOfAccountFull[0].GroupID) == config.GuestAccountGroupId {
				enrolled = false
			}

			var input inputs.UpdateCustomerInput
			input.ExternalId = &newMember.ExternalId
			input.Metadata = &newMember.Metadata
			input.Enrolled = &enrolled

			return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
		} else {
			slog.Info("                                              No account matched, need to create one")
			var input inputs.CreateCustomerInput
			input.FirstName = member.FirstName
			input.LastName = member.LastName
			input.Email = member.Email
			input.Phone = member.Phone

			accFull, err := o.createOrUpdateAccountFull(*conf, input)
			if err != nil {
				// Do not block logic flow when bepoz is down or error
				slog.Error("Could not call createOrUpdateAccountFull", "error", err)
				return member, nil
			}

			metadata := accFull.MapMetadata()

			ptrString := func(s string) *string {
				return &s
			}

			if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
				enrolled = false
			}

			newInput := inputs.UpdateCustomerInput{
				FirstName:  accFull.FirstName,
				LastName:   accFull.LastName,
				Email:      accFull.Email1st,
				ExternalId: ptrString(strconv.Itoa(accFull.AccountID)),
				Metadata:   &metadata,
				Enrolled:   &enrolled,
			}

			newInput.Phone = &member.Phone

			return repositories.GetMemberRepository().UpdateMember(ctx, member, newInput)
		}

	}

	return member, nil
}

func (o bepozProvider) isExternalIdPatternValid(externalId string) bool {
	// Define the regex pattern to match "sms|<alphanumeric>"
	pattern := `^sms\|[a-zA-Z0-9]+$`
	matched, err := regexp.MatchString(pattern, externalId)
	if err != nil {
		// Handle regex compilation error
		return false
	}
	return matched
}

func (b *bepozProvider) GetMemberByCode(ctx context.Context, orgId string, location string, code string) (*models.Member, error) {
	return nil, fmt.Errorf("GetMemberByCode is not supported by bepoz provider")
}
