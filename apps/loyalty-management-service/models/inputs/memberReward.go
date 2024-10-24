package inputs

type CreateMemberReward struct {
	MemberID     string `json:"memberId" dynamodbav:"memberId" validate:"required"`
	RewardRuleID string `json:"rewardRuleId" dynamodbav:"rewardRuleId" validate:"required"`
}

type UpdateMemberReward struct {
	IsClaimed bool `json:"isClaimed" dynamodbav:"isClaimed"`
}
