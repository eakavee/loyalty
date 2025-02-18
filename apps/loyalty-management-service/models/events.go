package models

type EventType int32

type Message struct {
	AggregateId   string
	AggregateType string
	EventType     EventType
	Data          []byte
}

type CombinedEvent struct {
	// Order Event fields
	OrderId         string  `json:"orderId"`
	StoreId         string  `json:"storeId"`
	OrganizationId  string  `json:"organizationId"`
	MemberId        string  `json:"memberId"`
	CreatedAt       string  `json:"createdAt"`
	StartingPoints  *int32  `json:"startingPoints"`
	RedeemedPoints  *int32  `json:"redeemedPoints"`
	EarnedPoints    *int32  `json:"earnedPoints"`
	RemainingPoints *int32  `json:"remainingPoints"`
	TotalSales      float64 `json:"totalSales"`
	Source          string  `json:"source"`
	UpdatedAt       string  `json:"updatedAt"`
	DeviceId        string  `json:"deviceId"`
	DueAt           string  `json:"dueAt"`
	AcceptedAt      string  `json:"acceptedAt"`

	// Aggregated fields
	TotalRedemptionCount int32 `json:"totalRedemptionCount"`
	TotalRedemptionValue int32 `json:"totalRedemptionValue"`

	// Redemption Events
	Redemptions []RedemptionEvent `json:"redemptions,omitempty"`

	// Unlocked Rewards
	UnlockedRewards []UnlockRewardEvent `json:"unlockedRewards,omitempty"`
}
