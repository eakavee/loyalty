package core

import (
	"context"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
)

func RedeemSignedUpRewards(ctx context.Context, orgId string, memberId string, order models.Order) (int32, []models.Redemption, error) {
	location := order.PosLocationId
	slog.Info("Handling redemptions", "location", location, "order ID", order.Id)
	memberRewardMap, err := GetMemberRewardMap(ctx, memberId)
	var redemptions []models.Redemption

	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
	}

	rulesMap, err := GetRewardRulesMap(ctx, orgId)
	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
		return 0, redemptions, err
	}

	var totalPoints int32 = 0
	for _, reward := range order.Loyalty.RedeemedRewards {
		isSignedUpEvent := rulesMap[reward.RewardId].EventType != nil && *rulesMap[reward.RewardId].EventType == "SIGN_UP"
		memberReward, found := memberRewardMap[reward.RewardId]
		if !found || !isSignedUpEvent {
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

		input := inputs.UpdateMemberReward{
			IsClaimed: true,
		}
		_, err = repositories.GetMemberRewardRepository().UpdateMemberReward(ctx, memberReward, input)
		if err != nil {
			return 0, redemptions, err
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
