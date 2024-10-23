package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"os"

	"github.com/oolio-group/dynago"
)

type GooglePassRepository struct{}

var googlePassRepo *GooglePassRepository

func GetGooglePassRepository() *GooglePassRepository {
	if googlePassRepo == nil {
		googlePassRepo = &GooglePassRepository{}
	}
	return googlePassRepo
}

func (repo GooglePassRepository) GetPassByMemberId(ctx context.Context, orgId string, memberId string) (*models.GooglePass, error) {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("googlepass#member#%s#membercard", memberId)
	var out models.GooglePass
	err, found := db.GetItem(ctx, dynago.StringValue(pk), dynago.StringValue(sk), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (repo GooglePassRepository) CreateMemberPass(ctx context.Context, orgId string, memberId string, model models.GooglePass) (*models.GooglePass, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("googlepass#member#%s#membercard", memberId))
	gs1pk := fmt.Sprintf("googleissuer#%s", os.Getenv("GOOGLE_ISSUER_ID"))
	gs1sk := fmt.Sprintf("membercard#org#%s#member#%s", orgId, memberId)
	model.Gs1pk = &gs1pk
	model.Gs1sk = &gs1sk

	if err := db.PutItem(ctx, pk, sk, model); err != nil {
		return nil, err
	}
	return &model, nil
}

func (repo GooglePassRepository) UpdateLastUpdatePass(ctx context.Context, orgId string, memberId string, pass models.GooglePass, lastUpdate int64) (*models.GooglePass, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("googlepass#member#%s#membercard", memberId))
	pass.UpdatedAt = lastUpdate

	if err := db.PutItem(ctx, pk, sk, pass); err != nil {
		return nil, err
	}

	return &pass, nil
}

func (repo GooglePassRepository) RemoveMemberPass(ctx context.Context, orgId string, memberId string) error {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("googlepass#member#%s#membercard", memberId)
	if err := db.DeleteItem(ctx, pk, sk); err != nil {
		return err
	}
	return nil
}
