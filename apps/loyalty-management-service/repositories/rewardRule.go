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

type RewardRuleRepository struct {
}

var rewardRuleInstance *RewardRuleRepository

func GetRewardRuleRepository() *RewardRuleRepository {
	if rewardRuleInstance == nil {
		rewardRuleInstance = &RewardRuleRepository{}
	}

	return rewardRuleInstance
}

func (r RewardRuleRepository) GetRewardRules(ctx context.Context, orgId, cursor string, limit int32) (*models.CursorPage[models.RewardRule], error) {
	condition := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk": dynago.StringValue("rewardrule#"),
	}

	type RewardRuleCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.RewardRule

	// <> checks if isDeleted is not equal to TRUE
	var filterExp string = "isDeleted <> :isDeleted"
	values[":isDeleted"] = dynago.BoolValue(bool(true))

	opts := []dynago.QueryOptions{
		dynago.WithFilter(filterExp),
		dynago.WithLimit(limit),
	}

	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[RewardRuleCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[RewardRuleCursor](nextCursor)
	result := &models.CursorPage[models.RewardRule]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}

func (r RewardRuleRepository) GetAllRewardRules(ctx context.Context, orgId string) ([]models.RewardRule, error) {
	conditions := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted"
	var out []models.RewardRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}

func (r RewardRuleRepository) GetRewardRuleById(ctx context.Context, orgId string, id string) (*models.RewardRule, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("rewardrule#%s", id))
	var out models.RewardRule
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	if out.IsDeleted {
		return nil, fmt.Errorf("deleted reward rule")
	}

	return &out, nil
}

func (r RewardRuleRepository) CreateRewardRule(ctx context.Context, orgId string, input inputs.CreateRewardRuleInput) (*models.RewardRule, error) {
	id := uuid.New()
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("rewardrule#%s", id.String()))

	rewardRule := &models.RewardRule{
		ID:              id.String(),
		Name:            input.Name,
		RewardType:      input.RewardType,
		Locations:       input.Locations,
		MaximumDiscount: input.MaximumDiscount,
		Payload:         input.Payload,
		PointsRequired:  input.PointsRequired,
	}

	if err := db.PutItem(ctx, pk, sk, rewardRule); err != nil {
		return nil, err
	}
	return rewardRule, nil
}

func (r RewardRuleRepository) UpdateRewardRule(ctx context.Context, rewardRule *models.RewardRule, input inputs.UpdateRewardRuleInput) (*models.RewardRule, error) {
	if len(input.Name) > 0 {
		rewardRule.Name = input.Name
	}
	if len(input.RewardType) > 0 {
		rewardRule.RewardType = input.RewardType
	}
	if len(input.Locations) > 0 {
		rewardRule.Locations = input.Locations
	}

	rewardRule.MaximumDiscount = input.MaximumDiscount
	rewardRule.PointsRequired = input.PointsRequired

	if input.Payload != nil {
		rewardRule.Payload = input.Payload
	}

	pk := dynago.StringValue(rewardRule.Pk)
	sk := dynago.StringValue(rewardRule.Sk)

	if err := db.PutItem(ctx, pk, sk, rewardRule); err != nil {
		return nil, err
	}

	return rewardRule, nil
}

func (r RewardRuleRepository) DeleteRewardRule(ctx context.Context, rewardRule *models.RewardRule) (*models.RewardRule, error) {
	rewardRule.IsDeleted = true

	pk := dynago.StringValue(rewardRule.Pk)
	sk := dynago.StringValue(rewardRule.Sk)
	if err := db.PutItem(ctx, pk, sk, rewardRule); err != nil {
		return nil, err
	}

	return nil, nil
}
