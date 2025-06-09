package oolio

import (
	"context"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
)

type OolioProvider struct{}

func (o OolioProvider) GetMemberBalance(ctx context.Context, orgId string, locationId string, id string) (*models.Balance, error) {
	return repositories.GetMemberRepository().GetMemberBalance(ctx, id)
}
func (o OolioProvider) GetMemberById(ctx context.Context, orgId string, locationId string, id string) (*models.Member, error) {
	return repositories.GetMemberRepository().GetMemberById(ctx, orgId, id)
}
func (o OolioProvider) ExistByEmailOrPhoneOrCode(ctx context.Context, orgId string, locationId string, email string, phone string, code string, exceptIds ...string) (*models.Member, error) {
	return repositories.GetMemberRepository().ExistByEmailOrPhoneOrCode(ctx, orgId, email, phone, code, exceptIds...)
}
func (o OolioProvider) CreateMember(ctx context.Context, orgId string, locationId string, input inputs.CreateCustomerInput) (*models.Member, error) {
	return repositories.GetMemberRepository().CreateMember(ctx, orgId, input)
}
func (o OolioProvider) CreateNewBalance(ctx context.Context, orgId string, locationId string, memberId string) (*models.Balance, error) {
	return repositories.GetMemberRepository().CreateNewBalance(ctx, memberId)
}
func (o OolioProvider) EnrolMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.EnrollCustomerInput) (*models.Member, error) {
	return repositories.GetMemberRepository().EnrolMember(ctx, member, input)
}
func (o OolioProvider) UpdateMemberBalance(ctx context.Context, orgId string, locationId string, input *models.Balance) (*models.Balance, error) {
	return repositories.GetMemberRepository().UpdateMemberBalance(ctx, input)
}
func (o OolioProvider) GetMemberByPhoneOrEmail(ctx context.Context, orgId string, locationId string, phone string, email string) (*models.Member, error) {
	return repositories.GetMemberRepository().GetMemberByPhoneOrEmail(ctx, orgId, phone, email)
}
func (o OolioProvider) UpdateMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.UpdateCustomerInput) (*models.Member, error) {
	return repositories.GetMemberRepository().UpdateMember(ctx, member, input)
}
func (o OolioProvider) GetProgram(ctx context.Context, orgId string, locationId string) (*models.Program, error) {
	return repositories.GetProgramRepository().GetProgram(ctx, orgId)
}
func (o OolioProvider) GetAvailableRewards(ctx context.Context, orgId string, memberId string, locationId string) (*models.RewardList, error) {
	return core.GetAvailableRewards(ctx, orgId, memberId, locationId)
}

func (o OolioProvider) GetMemberByCode(ctx context.Context, orgId string, locationId string, code string) (*models.Member, error) {
	return repositories.GetMemberRepository().GetMemberByCode(ctx, orgId, code)
}
