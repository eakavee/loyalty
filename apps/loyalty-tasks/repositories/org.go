package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-tasks/models"

	"github.com/oolio-group/dynago"
	"github.com/oolio-group/dynago/pagination"
)

type OrgRepository struct {
}

var OrgInstance *OrgRepository

func GetOrgRepository() *OrgRepository {
	if OrgInstance == nil {
		OrgInstance = &OrgRepository{}
	}
	return OrgInstance
}

func (r OrgRepository) GetOrgs(ctx context.Context, cursor string, limit *int32) (*models.CursorPage[models.Org], error) {
	condition := "gs2pk = :gs2pk AND begins_with(gs2sk, :gs2sk)"

	values := map[string]dynago.Attribute{
		":gs2pk":   dynago.StringValue("organizations"),
		":gs2sk":   dynago.StringValue("org#"),
		":enabled": dynago.BoolValue(true),
	}

	type OrgCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.Org
	opts := []dynago.QueryOptions{
		dynago.WithFilter("enabled = :enabled"),
		dynago.WithIndex("gsi2"),
	}

	if limit != nil {
		opts = append(opts, dynago.WithLimit(*limit))
	}

	if cursor != "" {
		cursorKey, _ := pagination.Decode[OrgCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[OrgCursor](nextCursor)
	result := &models.CursorPage[models.Org]{
		NextCursor: encodedCursor,
		Items:      out,
	}

	if limit != nil {
		result.Limit = *limit
	}

	return result, nil
}

func (r OrgRepository) GetOrgGeneralSetting(ctx context.Context, orgId string) (*models.Org, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue("generalsettings")
	var out models.Org
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	return &out, nil
}

func (r OrgRepository) UpdateOrg(ctx context.Context, org *models.Org) (*models.Org, error) {
	pk := dynago.StringValue(org.Pk)
	sk := dynago.StringValue(org.Sk)

	gs2pk := "organizations"
	gs2sk := fmt.Sprintf("org#%s", org.GetOrgId())

	org.Gs2pk = &gs2pk
	org.Gs2sk = &gs2sk

	if err := db.PutItem(ctx, pk, sk, org); err != nil {
		return nil, err
	}

	return org, nil
}
