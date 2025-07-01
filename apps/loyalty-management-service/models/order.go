package models

// Minimal order schema definition for loyalty functionalities
type Order struct {
	Id                   string       `json:"id"`
	ExternalOrderRef     string       `json:"externalOrderRef"`
	PosLocationId        string       `json:"posLocationId"`
	Status               string       `json:"status"`
	Type                 string       `json:"type"`
	Items                []OrderItem  `json:"items"`
	TotalAfterSurcounts  float32      `json:"totalAfterSurcounts"`
	TotalBeforeSurcounts float32      `json:"totalBeforeSurcounts"`
	Taxes                []OrderTax   `json:"taxes"`
	Loyalty              OrderLoyalty `json:"loyalty"`
	Tip                  int32        `json:"tip"`
	Surcounts            []Surcounts  `json:"surcounts"`
	CreatedAt            string       `json:"createdAt"`
	Organization         string       `json:"organization"`
	UpdatedAt            string       `json:"updatedAt"`
	Source               string       `json:"source"`
	Partner              *string      `json:"partner,omitempty"`
	DeviceId             *string      `json:"deviceId"`
	DueAt                string       `json:"dueAt"`
	AcceptedAt           string       `json:"acceptedAt"`
}

type OrderItem struct {
	PosId                string         `json:"posId"`
	Quantity             float64        `json:"quantity"`
	UnitPrice            int32          `json:"unitPrice"`
	Type                 string         `json:"type,omitempty"`
	TotalAfterSurcounts  int32          `json:"totalAfterSurcounts,omitempty"`
	TotalBeforeSurcounts int32          `json:"totalBeforeSurcounts,omitempty"`
	Taxes                []OrderTax     `json:"taxes,omitempty"`
	Status               string         `json:"status"`
	Surcounts            []Surcounts    `json:"surcounts"`
	IncludedItems        []IncludedItem `json:"includedItems"`
}

type IncludedItem struct {
	PosId    string `json:"posId"`
	Quantity int32  `json:"quantity"`
}

type OrderTax struct {
	Name string `json:"name"`
	// Tax amount in %
	Amount int32 `json:"amount"`
	// tax type in % or $
	Type           string `json:"type"`
	IsTaxInclusive bool   `json:"isTaxInclusive"`
	// Tax value in cents
	Value int32 `json:"value"`
}

type OrderLoyalty struct {
	MemberId        string        `json:"memberId"`
	RedeemedRewards []OrderReward `json:"redeemedRewards"`
}

type OrderReward struct {
	RewardId string `json:"rewardId"`
	Quantity int    `json:"quantity"`
}

type Surcounts struct {
	PosId    string `json:"posId"`
	Category string `json:"category"`
	Value    int32  `json:"value"`
}

type OrderEvent struct {
	OrderId              string
	OrganizationId       string
	StoreId              string
	MemberId             string
	MemberName           string
	MemberEmail          string
	MemberPhone          string
	CreatedAt            string
	TotalSales           float64
	StartingPoints       *int32
	RedeemedPoints       *int32
	EarnedPoints         *int32
	RemainingPoints      *int32
	Loyalty              OrderLoyalty
	UnlockedRewards      []UnlockRewardEvent
	TotalRedemptionCount int32
	TotalRedemptionValue int32
	UpdatedAt            string
	Source               string
	Partner              *string
	Surcounts            []Surcounts
	AcceptedAt           string
	DueAt                string
	DeviceId             *string
	Type                 string
}
