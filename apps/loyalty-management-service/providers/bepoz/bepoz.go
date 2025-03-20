package bepoz

import (
	"context"
	"errors"
	"fmt"
	"oolio/loyalty-management-service/domain/pos/bepoz/accounts"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	oomResponse "oolio/loyalty-management-service/models/res"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"regexp"
	"slices"
	"strconv"
	"strings"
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

func NewProvider() *bepozProvider {
	return &bepozProvider{}
}

func (o bepozProvider) getSettings(ctx context.Context, orgId string, locationId string) (*oomResponse.PosConnectionSettings, error) {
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
	conf, err := o.getSettings(ctx, orgId, locationId)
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

	return o.getBepozBalance(*conf, orgId, *member)
}

func (o bepozProvider) GetMemberById(ctx context.Context, orgId string, locationId string, id string) (*models.Member, error) {
	// Call primary source to get member by id
	member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, id)
	if err != nil {
		return nil, err
	}

	if member == nil {
		return nil, errors.New("member not found")
	}

	conf, err := o.getSettings(ctx, orgId, locationId)
	if err != nil {
		return nil, err
	}

	out, err := o.getBepozAccountById(*conf, orgId, *member)
	if err != nil {
		return nil, err
	}

	member.Metadata = out.Metadata
	member.ExternalId = out.ExternalId
	member.FirstName = out.FirstName
	member.LastName = out.LastName
	member.Balance = out.Balance
	member.Enrolled = out.Enrolled

	return member, nil
}

func (o bepozProvider) ExistByEmailOrPhoneOrCode(ctx context.Context, orgId string, locationId string, email string, phone string, code string, exceptIds ...string) (*models.Member, error) {
	filtered := []string{}

	if len(exceptIds) > 0 {
		re, _ := regexp.Compile(`[^\w]`)
		for _, val := range exceptIds {
			member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, val)
			if err != nil {
				return nil, err
			}

			if member != nil {
				phone := re.ReplaceAllString(member.Phone, "")
				filtered = append(filtered, phone)
				filtered = append(filtered, strings.ToLower(member.Email))
				if len(member.ExternalId) > 0 {
					filtered = append(filtered, member.ExternalId)
				}
			}
		}
	}

	conf, err := o.getSettings(ctx, orgId, locationId)
	if err != nil {
		return nil, err
	}

	memberFound, err := o.validateAccountFull(*conf, orgId, email, phone, filtered...)
	if err != nil {
		return nil, err
	}

	if memberFound != nil {
		return memberFound, nil
	}

	return repositories.GetMemberRepository().ExistByEmailOrPhoneOrCode(ctx, orgId, email, phone, code, exceptIds...)
}

func (o bepozProvider) CreateMember(ctx context.Context, orgId string, locationId string, input inputs.CreateCustomerInput) (*models.Member, error) {
	conf, err := o.getSettings(ctx, orgId, locationId)
	if err != nil {
		return nil, err
	}

	accFull, err := o.createOrUpdateAccountFull(*conf, orgId, input)
	if err != nil {
		return nil, err
	}

	newInput := accFull.MapMemberInput()
	enrolled := true
	config := conf
	if fmt.Sprintf("%d", *accFull.GroupID) == config.GuestAccountGroupId {
		enrolled = false
	}

	newInput.Enrolled = &enrolled

	return repositories.GetMemberRepository().CreateMember(ctx, orgId, newInput)
}

func (o bepozProvider) CreateNewBalance(ctx context.Context, orgId string, locationId string, memberId string) (*models.Balance, error) {
	// Call primary source to get member by id
	member, err := repositories.GetMemberRepository().GetMemberById(ctx, orgId, memberId)
	if err != nil {
		return nil, err
	}

	if member == nil {
		return nil, errors.New("member not found")
	}

	conf, err := o.getSettings(ctx, orgId, locationId)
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
	conf, err := o.getSettings(ctx, orgId, locationId)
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
	return member, nil
}

func (o bepozProvider) UpdateMemberBalance(ctx context.Context, orgId string, locationId string, input *models.Balance) (*models.Balance, error) {
	// >> using oolio repo to UpdateMemberBalance
  return repositories.GetMemberRepository().UpdateMemberBalance(ctx, input)
}

func (o bepozProvider) GetMemberByPhoneOrEmail(ctx context.Context, orgId string, locationId string, phone string, email string) (*models.Member, error) {
	// >> using oolio repo to GetMemberByPhoneOrEmail
  return repositories.GetMemberRepository().GetMemberByPhoneOrEmail(ctx, orgId, phone, email)
}

func (o bepozProvider) UpdateMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.UpdateCustomerInput) (*models.Member, error) {
	conf, err := o.getSettings(ctx, orgId, locationId)
	if err != nil {
		return nil, err
	}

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
		in.Mobile = input.Phone
	} else {
		in.Mobile = &member.Phone
	}

	// update account in bepoz first
	accFull, err := o.updateAccountFull(*conf, in)
	if err != nil {
		return nil, err
	}

	newMember := accFull.MapMember()
	member.Metadata = newMember.Metadata

	// then update in loyaltyDB
	return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
}

func (o bepozProvider) getBepozBalance(config oomResponse.PosConnectionSettings, orgId string, member models.Member) (*models.Balance, error) {
	if len(member.ExternalId) == 0 {
		return nil, errors.New("member not found")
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

/**
  Private functions, just available for bepoz-provider only
*/

func (o bepozProvider) getBepozAccountById(config oomResponse.PosConnectionSettings, orgId string, member models.Member) (*models.Member, error) {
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
func (o bepozProvider) createOrUpdateAccountFull(config oomResponse.PosConnectionSettings, orgId string, input inputs.CreateCustomerInput) (*accounts.AccountFull, error) {
	accountProfile, err := o.findAccountFullByPhoneAndEmail(config, orgId, input.Phone, input.Email)
	if err != nil {
		return nil, err
	}

	if accountProfile != nil {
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
		accFull, error := o.updateAccountFull(config, in)
		if error != nil {
			return nil, error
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

func (o bepozProvider) validateAccountFull(config oomResponse.PosConnectionSettings, orgId string, email string, phone string, filtered ...string) (*models.Member, error) {

	accountProfile, err := accounts.Get(config, &phone, nil)
	if err != nil && err.Error() != "account not found" {
		return nil, err
	}

	if (accounts.AccountFull{}) != accountProfile {
		// update mode
		if len(filtered) > 0 {
			if !slices.Contains(filtered, *accountProfile.Email1st) && !slices.Contains(filtered, strconv.Itoa(accountProfile.AccountID)) && !strings.EqualFold(*accountProfile.Email1st, email) {
				member := accountProfile.MapMember()
				return &member, nil
			}

		} else {
			// create mode
			if !strings.EqualFold(*accountProfile.Email1st, email) {
				member := accountProfile.MapMember()
				return &member, nil
			}
		}

	}

	accountProfile, err = accounts.Get(config, nil, &email)
	if err != nil && err.Error() != "account not found" {
		return nil, err
	}

	if (accounts.AccountFull{}) != accountProfile {
		re, _ := regexp.Compile(`[^\w]`)
		cleanPhone := re.ReplaceAllString(phone, "")
		cleanMobile := re.ReplaceAllString(*accountProfile.Mobile, "")

		// update mode
		if len(filtered) > 0 {
			if !slices.Contains(filtered, cleanMobile) && !slices.Contains(filtered, strconv.Itoa(accountProfile.AccountID)) {
				member := accountProfile.MapMember()
				return &member, nil
			}
		} else {
			if cleanMobile != cleanPhone {
				member := accountProfile.MapMember()
				return &member, nil
			}
		}

	}

	return nil, nil
}

func (o bepozProvider) retrieveAccountBalance(config oomResponse.PosConnectionSettings, accountId int) (accounts.AccBalance, error) {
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
	re, _ := regexp.Compile(`[^\w]`)
	phone := re.ReplaceAllString(*input.Mobile, "")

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
	re, _ := regexp.Compile(`[^\w]`)
	phone := re.ReplaceAllString(*input.Mobile, "")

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

func (o bepozProvider) findAccountFullByPhoneAndEmail(config oomResponse.PosConnectionSettings, orgId string, phone string, email string) (*accounts.AccountFull, error) {
	accountProfile, err := accounts.Get(config, &phone, nil)
	if err != nil && err.Error() != "account not found" {
		return nil, err
	}

	if (accounts.AccountFull{}) != accountProfile {
		if strings.EqualFold(*accountProfile.Email1st, email) {
			return &accountProfile, nil
		}
	}

	accountProfile, err = accounts.Get(config, nil, &email)
	if err != nil && err.Error() != "account not found" {
		return nil, err
	}

	if (accounts.AccountFull{}) != accountProfile {
		if accountProfile.Mobile == &phone {
			return &accountProfile, nil
		}
	}

	return nil, nil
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
	re, _ := regexp.Compile(`[^\w]`)
	phone := re.ReplaceAllString(member.Phone, "")

	return bepozAccountInput{
		FirstName: &member.FirstName,
		LastName:  &member.LastName,
		Email1st:  &member.Email,
		Mobile:    &phone,
		AccountID: AccountID,
		GroupID:   getGroupID(),
	}
}
