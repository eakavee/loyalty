package models

type Redemption struct {
	BaseModel

	Id              string         `json:"id" dynamodbav:"id"`
	MemberId        string         `json:"memberId" dynamodbav:"memberId"`
	OrderId         string         `json:"orderId" dynamodbav:"orderId"`
	LocationId      string         `json:"locationId" dynamodbav:"locationId"`
	RedeemedReward  RedeemedReward `json:"redeemedReward" dynamodbav:"redeemedReward"`
	BalanceConsumed int32          `json:"balanceConsumed" dynamodbav:"balanceConsumed"`
	Timestamp       int64          `json:"timestamp" dynamodbav:"timestamp"`
}

type RedeemedReward struct {
	Reward   RewardRule `json:"reward" dynamodbav:"reward"`
	Quantity int        `json:"quantity" dynamodbav:"quantity"`
}
