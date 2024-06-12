package models

type EstimatedSnapshot struct {
	PointsEarned     int32        `json:"pointsEarned"`
	AvailableBalance int32        `json:"availableBalance"`
	AvailableRewards []RewardRule `json:"availableRewards"`
}
