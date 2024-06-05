package core

import (
	"context"
	"fmt"
	"log"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
)

// GetAvailableReward filters the available rewards based on the available balance.
// It takes the available balance and a list of reward rules as input.
// It returns a filtered list of reward rules.
func GetAvailableRewards(ctx context.Context, orgId string, memberId string) (*models.RewardList, error) {
	memberRepo := repositories.GetMemberRepository()
	balance, err := memberRepo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		return nil, err
	}

	if balance.AvailableBalance == 0 {
		return &models.RewardList{
			AvailableRewards: make([]models.RewardRule, 0),
		}, nil
	}

	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, err := rewardRepo.GetAllRewardRules(ctx, orgId)
	if err != nil {
		fmt.Printf("Error getting reward rules: %s", err.Error())
		return &models.RewardList{
			AvailableRewards: make([]models.RewardRule, 0),
			AvailableBalance: balance.AvailableBalance,
		}, err
	}

	filteredRewardRules := make([]models.RewardRule, 0)

	for _, reward := range rewardRules {
		if reward.PointsRequired <= balance.AvailableBalance {
			filteredRewardRules = append(filteredRewardRules, reward)
		}
	}

	// Update the original reward rules with the filtered list and return
	reward := models.RewardList{
		AvailableRewards: filteredRewardRules,
		AvailableBalance: balance.AvailableBalance,
	}
	return &reward, nil
}

func EstimatePointsRedeemed(ctx context.Context, orgId string, order models.Order) (int32, error) {
	if len(order.Loyalty.RedeemedRewards) == 0 {
		return 0, nil
	}
	rewardRulesRepo := repositories.GetRewardRuleRepository()
	allRules, err := rewardRulesRepo.GetAllRewardRules(ctx, orgId)
	if err != nil {
		return 0, err
	}
	var pointsRedeemed int32 = 0

	for _, reward := range order.Loyalty.RedeemedRewards {
		ruleIndex := findRuleIndex(allRules, reward.RewardId)
		if ruleIndex != -1 {
			pointsRedeemed += allRules[ruleIndex].PointsRequired * int32(reward.Quantity)
		}
	}

	return pointsRedeemed, nil
}

// Helper function to find the index of a rule based on id
func findRuleIndex(allRules []models.RewardRule, rewardId string) int {
	for i, rule := range allRules {
		if rule.ID == rewardId {
			return i
		}
	}
	return -1
}
