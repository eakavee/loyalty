package core

import (
	"context"
	"log"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
)

func RedeemRewards(ctx context.Context, orgId string, memberId string, order models.Order) (int32, error) {
	location := order.PosLocationId
	log.Printf("Handling redemptions for location: %s, order ID: %s", location, order.Id)
	rulesMap, err := GetRewardRulesMap(ctx, orgId)
	if err != nil {
		log.Printf("Error getting reward rules: %s", err.Error())
		return 0, err
	}
	var redemptions []models.Redemption
	var totalPoints int32 = 0
	for _, reward := range order.Loyalty.RedeemedRewards {
		redemption := GenerateRedemptionRecord(ctx, location, memberId, order.Id, reward, rulesMap[reward.RewardId])
		memberActivity := models.Activity{
			Action:        string(constants.Action(constants.REDEEMED_REWARDS)),
			BalanceChange: &redemption.BalanceConsumed,
			Payload: &models.RedeemedRewardPayload{
				AppliedReward: models.AppliedReward{
					Reward:                rulesMap[reward.RewardId],
					AppliedRewardQuantity: int16(reward.Quantity),
				},
			},
		}
		err := MemberActivities(ctx, orgId, memberId, order.PosLocationId, memberActivity)
		if err != nil {
	    log.Printf("Error creating activity: %s", err.Error())
		}
		redemptions = append(redemptions, redemption)

		totalPoints -= redemption.BalanceConsumed
	}

	if len(redemptions) > 0 {
		redemptionRepo := repositories.GetRedemptionRepository()
		if _, err := redemptionRepo.SaveRedemptions(ctx, orgId, memberId, order.Id, redemptions); err != nil {
			log.Printf("Error persisting reward redemptions: %s", err.Error())
			return 0, err
		}
	}

	return totalPoints, nil
}

func GenerateRedemptionRecord(ctx context.Context, location string, memberId string, orderId string, orderReward models.OrderReward, rule models.RewardRule) models.Redemption {
	return models.Redemption{
		MemberId:   memberId,
		LocationId: location,
		OrderId:    orderId,
		RedeemedReward: models.RedeemedReward{
			Reward:   rule,
			Quantity: orderReward.Quantity,
		},
		BalanceConsumed: rule.PointsRequired * int32(orderReward.Quantity),
	}
}

func GetRewardRulesMap(ctx context.Context, orgId string) (map[string]models.RewardRule, error) {
	rewardRules, err := repositories.GetRewardRuleRepository().GetAllRewardRules(ctx, orgId)
	if err != nil {
		return nil, err
	}

	result := make(map[string]models.RewardRule)
	for _, rule := range rewardRules {
		result[rule.ID] = rule
	}

	return result, nil
}
