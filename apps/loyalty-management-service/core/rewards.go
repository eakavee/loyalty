package core

import (
	"context"
	"log"
	"log/slog"
	"oolio/loyalty-management-service/constants"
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

	availableRewards, err := CalculateAvailableRewards(ctx, orgId, balance.AvailableBalance, locationId, memberId)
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
			if allRules[ruleIndex].PointsRequired != nil {
				pointsRedeemed += *allRules[ruleIndex].PointsRequired * int32(reward.Quantity)
			}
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

func CalculateAvailableRewards(ctx context.Context, orgId string, balance int32, locationId string, memberId string) ([]models.RewardRule, error) {
	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, err := rewardRepo.GetAllRewardRules(ctx, orgId)
	if err != nil {
		slog.Error("Error getting reward rules:", "error", err)
		return make([]models.RewardRule, 0), err
	}

	memberRewardMap, err := GetMemberRewardMap(ctx, memberId)

	if err != nil {
		return nil, err
	}

	filteredRewardRules := make([]models.RewardRule, 0)

	for _, reward := range rewardRules {
		memberReward, found := memberRewardMap[reward.ID]
		if reward.EventType != nil && *reward.EventType != "" && *reward.EventType != constants.NONE && !found {
			continue // Skip if association not found
		}
		if reward.EventType == nil || *reward.EventType == "" || *reward.EventType == constants.NONE {
			if reward.PointsRequired != nil && *reward.PointsRequired > balance {
				continue // Skip if points are insufficient
			}
		}

		// to show personalized reward expiry date
		if found && memberReward.IsActive && memberReward.ExpiresAt != nil {
			reward.Expiry = &models.ExpiryOption{
				DateRange: models.DateRange{
					EndDate: memberReward.ExpiresAt,
				},
			}
		}

		// Check if the reward applies to the given location
		if len(locationId) == 0 || slices.Contains(reward.Locations, locationId) {
			filteredRewardRules = append(filteredRewardRules, reward)
		}
	}

	return filteredRewardRules, nil
}

func GetNewlyAvailableRewards(prevAvailableRewards, newlyAvailableRewards []models.RewardRule) []models.RewardRule {
	prevRewardMap := make(map[string]struct{})
	for _, rule := range prevAvailableRewards {
		prevRewardMap[rule.ID] = struct{}{}
	}

	var result []models.RewardRule
	for _, rule := range newlyAvailableRewards {
		if _, found := prevRewardMap[rule.ID]; !found {
			result = append(result, rule)
		}
	}

	return result
}
