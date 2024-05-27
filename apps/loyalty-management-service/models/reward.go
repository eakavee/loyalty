package models

type RewardList struct {
	AvailableRewards *[]RewardRule `json:"availableRewards"`
	AvailableBalance *int32        `json:"availableBalance"`
}
