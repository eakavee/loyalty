package models

type MemberReward struct {
	BaseModel
	MemberID     string `json:"memberId" dynamodbav:"memberId"`
	RewardRuleID string `json:"rewardRuleId" dynamodbab:"rewardRuleId"`
	AwardedAt    int64  `json:"awardedAt" dynamodbav:"awardedAt"`
	IsClaimed    bool   `json:"isClaimed" dynamodbav:"isClaimed"`
	IsActive     bool   `json:"isActive" dynamodbav:"isActive"`
}
