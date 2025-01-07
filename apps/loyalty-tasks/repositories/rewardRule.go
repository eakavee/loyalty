package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-tasks/constants"
	"oolio/loyalty-tasks/models"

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
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":isDeleted": dynago.BoolValue(true),
		":eventType": dynago.StringValue(string(eventType)),
	}
	filter := "eventType = :eventType AND isDeleted <> :isDeleted"
	var out []models.RewardRule
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}
