package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-tasks/constants"
	"oolio/loyalty-tasks/models"
	"time"

	"github.com/oolio-group/dynago"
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

func (r RewardRuleRepository) GetRewardRuleByType(ctx context.Context, orgId string, eventType constants.RewardEventType) ([]models.RewardRule, error) {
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
