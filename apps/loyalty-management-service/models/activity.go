package models

type Activity struct {
	BaseModel
	ID            string         `json:"id" dynamodbav:"id"`
	Action        string         `json:"action" dynamodbav:"action"`
	OrgId         string         `json:"orgId" dynamodbav:"orgId"`
	LocationId    string         `json:"locationId" dynamodbav:"locationId"`
	MemberId      string         `json:"memberId" dynamodbav:"memberId"`
	BalanceChange *int32         `json:"balanceChange" dynamodbav:"balanceChange"`
	Payload       *RewardPayload `json:"payload" dynamodbav:"payload"`
	Timestamp     int64          `json:"timestamp" dynamodbav:"timestamp"`
}

type RewardPayload struct {
	AppliedReward AppliedReward `json:"appliedReward" dynamodbav:"appliedReward"`
}

type AppliedReward struct {
	Reward                RewardRule `json:"reward" dynamodbav:"reward"`
	AppliedRewardQuantity int16      `json:"appliedRewardQuantity" dynamodbav:"appliedRewardQuantity"`
}
