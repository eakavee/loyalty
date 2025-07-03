package core

import (
	"context"
	"encoding/json"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
)

func RedeemRewards(ctx context.Context, orgId string, memberId string, order models.Order) (int32, []models.Redemption, error) {
	location := order.PosLocationId

	slog.Info("Handling redemptions", "location", location, "order ID", order.Id)
	memberRewardMap, err := GetMemberRewardMap(ctx, memberId)
	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
	}

	// Merge claimed rewards for 'on account' that are not yet calculated until the order is completed
	if order.Id != "" {
		memberRewardMapWithOrder, err := GetMemberRewardMapClaimedByOrder(ctx, memberId, order.Id)
		if err != nil {
			slog.Error("Error getting reward rules claimed by order", "error", err)
		} else {
			for k, v := range memberRewardMapWithOrder {
				memberRewardMap[k] = v
			}
		}
	}

	var redemptions []models.Redemption
	rulesMap, err := GetRewardRulesMap(ctx, orgId)
	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
		return 0, redemptions, err
	}

	var totalPoints int32 = 0
	for _, reward := range order.Loyalty.RedeemedRewards {
		isEventBased := rulesMap[reward.RewardId].EventType != nil && *rulesMap[reward.RewardId].EventType != "" && *rulesMap[reward.RewardId].EventType != constants.NONE
		memberReward, found := memberRewardMap[reward.RewardId]
		if !found && isEventBased {
			continue
		}
		redemption := GenerateRedemptionRecord(ctx, location, memberId, order.Id, reward, rulesMap[reward.RewardId])
		memberActivity := models.Activity{
			Action:        string(constants.Action(constants.REDEEMED_REWARDS)),
			BalanceChange: &redemption.BalanceConsumed,
			Payload: &models.RewardPayload{
				AppliedReward: models.AppliedReward{
					Reward:                rulesMap[reward.RewardId],
					AppliedRewardQuantity: int16(reward.Quantity),
				},
			},
		}
		err := BatchActivityToCtx(ctx, orgId, memberId, order.PosLocationId, memberActivity)
		if err != nil {
			slog.Error("Error creating activity:", "error", err)
		}
		redemptions = append(redemptions, redemption)

		if rulesMap[reward.RewardId].EventType != nil && *rulesMap[reward.RewardId].EventType != "" && *rulesMap[reward.RewardId].EventType != constants.NONE {
			input := inputs.UpdateMemberReward{
				IsClaimed: true,
			}
			_, err := repositories.GetMemberRewardRepository().UpdateMemberReward(ctx, memberReward, input)
			if err != nil {
				return 0, redemptions, err
			}
		}
		totalPoints -= redemption.BalanceConsumed
	}

	if len(redemptions) > 0 {
		var err error
		redemptionRepo := repositories.GetRedemptionRepository()
		redemptions, err = redemptionRepo.SaveRedemptions(ctx, orgId, memberId, order.Id, redemptions)
		if err != nil {
			slog.Error("Error persisting reward redemptions:", "error", err)
			return 0, redemptions, err
		}
	}

	return totalPoints, redemptions, nil
}

func GenerateRedemptionRecord(ctx context.Context, location string, memberId string, orderId string, orderReward models.OrderReward, rule models.RewardRule) models.Redemption {
	var balanceConsumed int32 = 0
	if rule.PointsRequired != nil {
		balanceConsumed = *rule.PointsRequired * int32(orderReward.Quantity)
	}
	return models.Redemption{
		MemberId:   memberId,
		LocationId: location,
		OrderId:    orderId,
		RedeemedReward: models.RedeemedReward{
			Reward:   rule,
			Quantity: orderReward.Quantity,
		},
		BalanceConsumed: balanceConsumed,
	}
}

func GetRewardRulesMap(ctx context.Context, orgId string) (map[string]models.RewardRule, error) {
	rewardRules, err := repositories.GetRewardRuleRepository().GetAllRewardRules(ctx, orgId)
	if err != nil {
		return nil, err
	}

	if memberRewardJSON, err := json.MarshalIndent(rewardRules, "", "  "); err != nil {
		slog.Error("Error marshalling memberReward:", "error", err)
	} else {
		slog.Info("Member Reward:\n", "memberRewardJSON", memberRewardJSON)
	}

	result := make(map[string]models.RewardRule)
	for _, rule := range rewardRules {
		result[rule.ID] = rule
	}

	return result, nil
}

func GetMemberRewardMap(ctx context.Context, memberId string) (map[string]models.MemberReward, error) {
	memberRewards, err := repositories.GetMemberRewardRepository().GetAllMemberRewards(ctx, memberId)
	if err != nil {
		return nil, err
	}

	result := make(map[string]models.MemberReward)
	for _, memberReward := range *memberRewards {
		result[memberReward.GetRewardRuleId()] = memberReward
	}

	return result, nil
}

func GetMemberRewardMapClaimedByOrder(ctx context.Context, memberId string, orderId string) (map[string]models.MemberReward, error) {
	memberRewards, err := repositories.GetMemberRewardRepository().GetAllMemberRewardsClaimedByOrder(ctx, memberId, orderId)
	if err != nil {
		return nil, err
	}

	result := make(map[string]models.MemberReward)
	for _, memberReward := range *memberRewards {
		result[memberReward.GetRewardRuleId()] = memberReward
	}

	return result, nil
}
