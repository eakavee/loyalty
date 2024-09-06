package core

import (
	"context"
	"fmt"
	"log"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"slices"
)

// GetAvailableReward filters the available rewards based on the available balance.
// It takes the available balance and a list of reward rules as input.
// It returns a filtered list of reward rules.
func GetAvailableRewards(ctx context.Context, orgId string, memberId string, locationId string) (*models.RewardList, error) {
	memberRepo := repositories.GetMemberRepository()
	balance, err := memberRepo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		return nil, err
	}

	availableRewards, err := CalculateAvailableRewards(ctx, orgId, balance.AvailableBalance, locationId)
	if err != nil {
		return nil, err
	}
	// Update the original reward rules with the filtered list and return
	reward := models.RewardList{
		AvailableRewards: availableRewards,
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
	return slices.IndexFunc(allRules, func(rr models.RewardRule) bool {
		return rr.ID == rewardId
	})
}

func CalculateAvailableRewards(ctx context.Context, orgId string, balance int32, locationId string) ([]models.RewardRule, error) {
	if balance == 0 {
		return make([]models.RewardRule, 0), nil
	}

	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, err := rewardRepo.GetAllRewardRules(ctx, orgId)
	if err != nil {
		fmt.Printf("Error getting reward rules: %s", err.Error())
		return make([]models.RewardRule, 0), err
	}

	filteredRewardRules := make([]models.RewardRule, 0)

	for _, reward := range rewardRules {
		if reward.PointsRequired <= balance && (len(locationId) == 0 || slices.Contains(reward.Locations, locationId)) {
			filteredRewardRules = append(filteredRewardRules, reward)
		}
	}

	return filteredRewardRules, nil
}

func GetNewlyAvailableRewards(prevAvailableReward []models.RewardRule, newlyAvailableRewards []models.RewardRule) []string {
	ruleSet := make(map[string]bool)
	if len(newlyAvailableRewards) == 0 {
		return make([]string, 0)
	}
	for _, rule := range prevAvailableReward {
		ruleSet[rule.Name] = true
	}

	var result []string
	for _, rule := range newlyAvailableRewards {
		if !ruleSet[rule.Name] {
			result = append(result, rule.Name)
		}
	}

	return result
}
