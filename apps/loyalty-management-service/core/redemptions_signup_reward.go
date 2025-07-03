package core

import (
	"context"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
)

func RedeemSignUpRewards(ctx context.Context, orgId string, memberId string, order models.Order) (int32, []models.Redemption, error) {
	location := order.PosLocationId
	slog.Info("Handling redemptions", "location", location, "order ID", order.Id)
	memberRewardMap, err := GetMemberRewardMap(ctx, memberId)
	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
	}

	var redemptions []models.Redemption
	rulesMap, err := GetRewardRulesMap(ctx, orgId)
	if err != nil {
		slog.Error("Error getting reward rules: %s", "error", err)
		return 0, redemptions, err
	}

	var totalPoints int32 = 0
	for _, reward := range order.Loyalty.RedeemedRewards {
		isSignUpEvent := rulesMap[reward.RewardId].EventType != nil && *rulesMap[reward.RewardId].EventType == constants.SIGN_UP
		memberReward, found := memberRewardMap[reward.RewardId]

		if !found || !isSignUpEvent {
			continue
		}

		// For audit log only, not save redemption here wait for order completed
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
			IsClaimed:      true,
			ClaimedOrderID: order.Id,
		}
		_, err = repositories.GetMemberRewardRepository().UpdateMemberReward(ctx, memberReward, input)
		if err != nil {
			return 0, redemptions, err
		}
		totalPoints -= redemption.BalanceConsumed
	}

	return totalPoints, redemptions, nil
}
