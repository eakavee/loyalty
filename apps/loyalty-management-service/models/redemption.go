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

type RedemptionEvent struct {
	OrderId              string  `json:"orderId"`
	OrganizationId       string  `json:"organizationId"`
	StoreId              string  `json:"storeId"`
	StoreName            string  `json:"storeName"`
	MemberId             string  `json:"memberId"`
	Quantity             int32   `json:"quantity"`
	RewardName           string  `json:"rewardName"`
	RewardId             string  `json:"rewardId"`
	TotalPointsRedeemed  int32   `json:"totalPointsRedeemed"`
	TotalSales           float64 `json:"totalSales"`
	RedemptionValue      int32   `json:"redemptionValue"`
	TotalRedemptionValue int32   `json:"totalRedemptionValue"`
	PointsRequired       int32   `json:"pointsRequired"`
	MaximumDiscount      int32   `json:"maximumDiscount"`
	MinimumSpend         int32   `json:"minimumSpend"`
	DiscountAmount       float32 `json:"discountAmount"`
	DiscountAmountType   string  `json:"discountAmountType"`
	RewardType           string  `json:"rewardType"`
	CreatedAt            string  `json:"createdAt"`
	UpdatedAt            string  `json:"updatedAt"`
	EventType            string  `json:"eventType"`
}
