package inputs

type CreateMemberReward struct {
	MemberID     string `json:"memberId" validate:"required"`
	RewardRuleID string `json:"rewardRuleId" validate:"required"`
	ExpiresAt    *int64 `json:"expiresAt"`
}

type UpdateMemberReward struct {
	IsClaimed bool `json:"isClaimed"`
	IsActive  bool `json:"isActive"`
}
