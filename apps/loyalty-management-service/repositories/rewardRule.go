package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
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
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":isDeleted": dynago.BoolValue(true),
		":zero":      dynago.NumberValue(0),
	}

	type RewardRuleCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.RewardRule

	// <> checks if isDeleted is not equal to TRUE
	var filterExp = "isDeleted <> :isDeleted AND pointsRequired > :zero"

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
		":pk":          dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":          dynago.StringValue("rewardrule#"),
		":isDeleted":   dynago.BoolValue(true),
		":isActive":    dynago.BoolValue(false),
		":currentTime": dynago.NumberValue(time.Now().UnixMilli()),
	}

	filter := "isDeleted <> :isDeleted AND isActive <> :isActive AND (attribute_not_exists(expiry) OR (attribute_not_exists(expiry.endDate) AND attribute_not_exists(expiry.startDate)) OR attribute_not_exists(expiry.startDate) AND (expiry.endDate >= :currentTime) OR (expiry.endDate >= :currentTime AND expiry.startDate <= :currentTime))"

	var out []models.RewardRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}

func (r RewardRuleRepository) GetEventBasedRewardRules(ctx context.Context, orgId string) ([]models.RewardRule, error) {
	conditions := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":isDeleted": dynago.BoolValue(true),
		":nullval":   &types.AttributeValueMemberNULL{Value: true},
	}
	filter := "isDeleted <> :isDeleted AND pointsRequired = :nullval"
	var out []models.RewardRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}

func (r RewardRuleRepository) GetAllNonPointBasedRewardRules(ctx context.Context, orgId string, eventType ...constants.MemberReward) ([]models.RewardRule, error) {
	conditions := "pk= :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":nullval":   &types.AttributeValueMemberNULL{Value: true},
		":isActive":  dynago.BoolValue(false),
		":isDeleted": dynago.BoolValue(true),
	}

	filterExp := "isDeleted <> :isDeleted AND pointsRequired = :nullval AND isActive <> :isActive"

	if len(eventType) > 0 {
		var eventTypeFilters []string
		for idx, event := range eventType {
			eventTypeFilters = append(eventTypeFilters, fmt.Sprintf("eventType = :eventType%d", idx))
			values[fmt.Sprintf(":eventType%d", idx)] = dynago.StringValue(string(event))
		}
		filterExp = fmt.Sprintf("%s AND (%s)", filterExp, strings.Join(eventTypeFilters, " OR "))
	}

	var out []models.RewardRule
	opts := []dynago.QueryOptions{
		dynago.WithFilter(filterExp),
	}
	if _, err := db.Query(ctx, conditions, values, &out, opts...); err != nil {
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

func (r RewardRuleRepository) GetRewardRuleByType(ctx context.Context, orgId string, eventType constants.MemberReward) ([]models.RewardRule, error) {
	conditions := "pk = :pk AND begins_with(sk,:sk)"
	values := map[string]dynago.Attribute{
		":pk":          dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":          dynago.StringValue("rewardrule#"),
		":isDeleted":   dynago.BoolValue(true),
		":isActive":    dynago.BoolValue(false),
		":eventType":   dynago.StringValue(string(eventType)),
		":currentTime": dynago.NumberValue(time.Now().UnixMilli()),
	}
	filter := "eventType = :eventType AND isDeleted <> :isDeleted AND isActive <> :isActive AND (attribute_not_exists(expiry) OR (attribute_not_exists(expiry.endDate) AND attribute_not_exists(expiry.startDate)) OR attribute_not_exists(expiry.startDate) AND (expiry.endDate >= :currentTime) OR (expiry.endDate >= :currentTime AND expiry.startDate <= :currentTime))"

	var out []models.RewardRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}

func (r RewardRuleRepository) CreateRewardRule(ctx context.Context, orgId string, input inputs.CreateRewardRuleInput) (*models.RewardRule, error) {
	id := uuid.New()
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("rewardrule#%s", id.String()))
	now := time.Now().UnixMilli()

	rewardRule := &models.RewardRule{
		ID:                    id.String(),
		Name:                  input.Name,
		RewardType:            input.RewardType,
		Locations:             input.Locations,
		MaximumDiscount:       input.MaximumDiscount,
		Payload:               input.Payload,
		PointsRequired:        input.PointsRequired,
		Description:           input.Description,
		EventType:             input.EventType,
		IsActive:              input.IsActive,
		MaxRedemptionPerOrder: input.MaxRedemptionPerOrder,
		MinimumSpend:          input.MinimumSpend,
		CreatedAt:             &now,
		UpdatedAt:             &now,
	}

	if input.Expiry == nil || ((input.Expiry.DynamicOption == nil || *input.Expiry.DynamicOption == "") && input.Expiry.StartDate == nil && input.Expiry.EndDate == nil) {
		rewardRule.Expiry = nil
	} else if input.Expiry.StartDate == nil && input.Expiry.EndDate != nil {
		rewardRule.Expiry = &models.ExpiryOption{
			DateRange: models.DateRange{EndDate: input.Expiry.EndDate},
			// Don't include StartDate at all, rather than setting it to nil
		}
	} else {
		rewardRule.Expiry = input.Expiry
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
	rewardRule.EventType = input.EventType
	rewardRule.Description = input.Description
	rewardRule.IsActive = input.IsActive
	rewardRule.MaxRedemptionPerOrder = input.MaxRedemptionPerOrder
	rewardRule.MinimumSpend = input.MinimumSpend
	if input.Expiry == nil || ((input.Expiry.DynamicOption == nil || *input.Expiry.DynamicOption == "") && input.Expiry.StartDate == nil && input.Expiry.EndDate == nil) {
		rewardRule.Expiry = nil
	} else {
		rewardRule.Expiry = input.Expiry
	}

	if input.Payload != nil {
		rewardRule.Payload = input.Payload
	}

	now := time.Now().UnixMilli()
	rewardRule.UpdatedAt = &now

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
