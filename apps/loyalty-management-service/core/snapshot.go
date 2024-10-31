package core

import (
	"context"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
)

func isRedeemed(rewardId string, redeemedRewards []models.OrderReward) bool {
	for _, redeemed := range redeemedRewards {
		if redeemed.RewardId == rewardId {
			return true
		}
	}
	return false
}

func EstimateSnapshot(ctx context.Context, orgId string, input inputs.EstimateSnapshotInput, memberId string) (*models.EstimatedSnapshot, error) {
	cleanOrder, err := ApplyFreeItemQuantityReduction(ctx, orgId, input.Order)
	if err != nil {
		return nil, err
	}

	pointsEarned, err := CalculatePointsForOrder(ctx, orgId, cleanOrder)
	if err != nil {
		return nil, err
	}
	pointsRedeemed, err := EstimatePointsRedeemed(ctx, orgId, input.Order)
	if err != nil {
		return nil, err
	}

	newBalance := input.CurrentBalance + pointsEarned - pointsRedeemed
	locationId := input.Order.PosLocationId
	availableRewards, err := CalculateAvailableRewards(ctx, orgId, newBalance, locationId, memberId)
	if err != nil {
		return nil, err
	}

	if len(input.Order.Loyalty.RedeemedRewards) > 0 {
		for i := 0; i < len(availableRewards); i++ {
			availableReward := availableRewards[i]
			if availableReward.EventType != nil && *availableReward.EventType != "" && *availableReward.EventType != constants.NONE {
				if isRedeemed(availableReward.ID, input.Order.Loyalty.RedeemedRewards) {
					availableRewards = append(availableRewards[:i], availableRewards[i+1:]...)
					i--
				}
			}
		}
	}

	return &models.EstimatedSnapshot{
		PointsEarned:     pointsEarned,
		AvailableBalance: newBalance,
		AvailableRewards: availableRewards,
	}, nil
}
