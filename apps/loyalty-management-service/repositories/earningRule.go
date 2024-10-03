package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"

	"github.com/google/uuid"
	"github.com/oolio-group/dynago"
	"github.com/oolio-group/dynago/pagination"
)

type EarningRuleRepository struct {
}

var earningRuleInstance *EarningRuleRepository

func GetEarningRuleRepository() *EarningRuleRepository {
	if earningRuleInstance == nil {
		earningRuleInstance = &EarningRuleRepository{}
	}

	return earningRuleInstance
}

func (r EarningRuleRepository) GetEarningRules(ctx context.Context, orgId string, cursor string, limit int32, locationId string) (*models.CursorPage[models.EarningRule], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk": dynago.StringValue("earningrule#"),
	}

	type EarningRuleCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.EarningRule

	// <> checks if isDeleted is not equal to TRUE
	var filterExp string

	if len(locationId) == 0 {
		filterExp = "isDeleted <> :isDeleted"
	} else {
		values[":locationId"] = dynago.StringValue(locationId)
		filterExp = "isDeleted <> :isDeleted AND contains(locations, :locationId)"
	}

	values[":isDeleted"] = dynago.BoolValue(bool(true))

	opts := []dynago.QueryOptions{
		dynago.WithFilter(filterExp),
		dynago.WithLimit(limit),
	}
	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[EarningRuleCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}
	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[EarningRuleCursor](nextCursor)
	result := &models.CursorPage[models.EarningRule]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}

func (r EarningRuleRepository) GetEarningRuleById(ctx context.Context, orgId string, id string) (*models.EarningRule, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("earningrule#%s", id))
	var out models.EarningRule
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	if out.IsDeleted {
		return nil, fmt.Errorf("deleted earning rule")
	}

	return &out, nil
}

func (r EarningRuleRepository) CreateEarningRule(ctx context.Context, orgId string, input inputs.CreateEarningRuleInput) (*models.EarningRule, error) {
	id := uuid.New()
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("earningrule#%s", id.String()))

	earningRule := &models.EarningRule{
		ID:           id.String(),
		Name:         input.Name,
		EarnBy:       input.EarnBy,
		PointsEarned: input.PointsEarned,
		Locations:    input.Locations,
		Payload:      input.Payload,
	}

	if err := db.PutItem(ctx, pk, sk, earningRule); err != nil {
		return nil, err
	}

	return earningRule, nil
}

func (r EarningRuleRepository) UpdateEarningRule(ctx context.Context, earningRule *models.EarningRule, input inputs.UpdateEarningRuleInput) (*models.EarningRule, error) {
	if len(input.EarnBy) > 0 {
		earningRule.EarnBy = input.EarnBy
	}
	if len(input.Name) > 0 {
		earningRule.Name = input.Name
	}
	if len(input.Locations) > 0 {
		earningRule.Locations = input.Locations
	}

	earningRule.PointsEarned = input.PointsEarned

	pk := dynago.StringValue(earningRule.Pk)
	sk := dynago.StringValue(earningRule.Sk)

	if input.Payload != nil {
		earningRule.Payload = input.Payload
	}

	if err := db.PutItem(ctx, pk, sk, earningRule); err != nil {
		return nil, err
	}

	return earningRule, nil
}

func (r EarningRuleRepository) DeleteEarningRule(ctx context.Context, earningRule *models.EarningRule) (*models.EarningRule, error) {
	earningRule.IsDeleted = true

	pk := dynago.StringValue(earningRule.Pk)
	sk := dynago.StringValue(earningRule.Sk)
	if err := db.PutItem(ctx, pk, sk, earningRule); err != nil {
		return nil, err
	}

	return nil, nil
}

func (r EarningRuleRepository) GetAllEarningRules(ctx context.Context, orgId string, locationId string) ([]models.EarningRule, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("earningrule#"),
		":isDeleted": dynago.BoolValue(true),
	}

	var filter string

	if len(locationId) == 0 {
		filter = "isDeleted <> :isDeleted"
	} else {
		values[":locationId"] = dynago.StringValue(locationId)
		filter = "isDeleted <> :isDeleted AND contains(locations, :locationId)"
	}

	var out []models.EarningRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return out, nil
}

func (r EarningRuleRepository) GetAllEarningRulesOfSameType(ctx context.Context, orgId string, earnBy string) ([]models.EarningRule, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("earningrule#"),
		":earnBy":    dynago.StringValue(earnBy),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted AND earnBy = :earnBy"
	var out []models.EarningRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return out, nil
}
