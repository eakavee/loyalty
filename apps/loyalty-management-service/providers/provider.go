package providers

import (
	"context"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
)

type LoyaltyProvider interface {
	GetMemberBalance(ctx context.Context, orgId string, locationId string, id string) (*models.Balance, error)
	GetMemberById(ctx context.Context, orgId string, locationId string, id string) (*models.Member, error)
	ExistByEmailOrPhoneOrCode(ctx context.Context, orgId string, locationId string, email string, phone string, code string, exceptIds ...string) (*models.Member, error)
	CreateMember(ctx context.Context, orgId string, locationId string, input inputs.CreateCustomerInput) (*models.Member, error)
	CreateNewBalance(ctx context.Context, orgId string, locationId string, memberId string) (*models.Balance, error)
	EnrolMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.EnrollCustomerInput) (*models.Member, error)
	UpdateMemberBalance(ctx context.Context, orgId string, locationId string, input *models.Balance) (*models.Balance, error)
	GetMemberByPhoneOrEmail(ctx context.Context, orgId string, locationId string, phone string, email string) (*models.Member, error)
	UpdateMember(ctx context.Context, orgId string, locationId string, member *models.Member, input inputs.UpdateCustomerInput) (*models.Member, error)
	GetProgram(ctx context.Context, orgId string, locationId string) (*models.Program, error)
	GetAvailableRewards(ctx context.Context, orgId string, memberId string, locationId string) (*models.RewardList, error)
	GetMemberByCode(ctx context.Context, orgId string, locationId string, code string) (*models.Member, error)
}
