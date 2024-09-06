package core

import (
	"context"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
)

func EstimateSnapshot(ctx context.Context, orgId string, input inputs.EstimateSnapshotInput) (*models.EstimatedSnapshot, error) {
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
	availableRewards, err := CalculateAvailableRewards(ctx, orgId, newBalance, locationId)
	if err != nil {
		return nil, err
	}

	return &models.EstimatedSnapshot{
		PointsEarned:     pointsEarned,
		AvailableBalance: newBalance,
		AvailableRewards: availableRewards,
	}, nil
}
