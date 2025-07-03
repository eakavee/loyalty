package inputs

type CreateMemberReward struct {
	MemberID     string `json:"memberId" validate:"required"`
	RewardRuleID string `json:"rewardRuleId" validate:"required"`
	ExpiresAt    *int64 `json:"expiresAt"`
	AwardedAt    *int64 `json:"awardedAt"`
}

type UpdateMemberReward struct {
	IsClaimed      bool   `json:"isClaimed"`
	IsActive       bool   `json:"isActive"`
	ClaimedOrderID string `json:"claimedOrderId,omitempty"`
}
