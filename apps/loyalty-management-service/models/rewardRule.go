package models

import "oolio/loyalty-management-service/constants"

// TODO: Enhance typesafety for payload

type RewardRule struct {
	BaseModel
	ID                    string                  `json:"id" dynamodbav:"id"`
	Name                  string                  `json:"name" dynamodbav:"name"`
	RewardType            string                  `json:"rewardType" dynamodbav:"rewardType"`
	Payload               interface{}             `json:"payload" dynamodbav:"payload"`
	Locations             []string                `json:"locations" dynamodbav:"locations"`
	MaximumDiscount       *float32                `json:"maximumDiscount" dynamodbav:"maximumDiscount"`
	PointsRequired        *int32                  `json:"pointsRequired" dynamodbav:"pointsRequired"`
	Description           string                  `json:"description" dynamodbav:"description"`
	EventType             *constants.MemberReward `json:"eventType" dynamodbav:"eventType,omitempty"`
	IsActive              bool                    `json:"isActive" dynamodbav:"isActive"`
	MaxRedemptionPerOrder *int16                  `json:"maxRedemptionPerOrder" dynamodbav:"maxRedemptionPerOrder,omitempty"`
	MinimumSpend          *float32                `json:"minimumSpend" dynamodbav:"minimumSpend,omitempty"`
	Expiry                *DateRange              `json:"expiry" dynamodbav:"expiry,omitempty"`
}

type DiscountAmount struct {
	Type   string  `json:"type" dynamodbav:"type"`
	Amount float32 `json:"amount" dynamodbav:"amount"`
}

type DiscountEntireSalePayload struct {
	DiscountAmount DiscountAmount `json:"discountAmount" dynamodbav:"discountAmount"`
}

type ApplicableRewardItems struct {
	ApplicableItems []RewardItem   `json:"applicableItems" dynamodbav:"applicableItems"`
	DiscountAmount  DiscountAmount `json:"discountAmount" dynamodbav:"discountAmount"`
}

type RewardItem struct {
	RefId          string          `json:"refId" dynamodbav:"refId"`
	Type           string          `json:"type" dynamodbav:"type"`
	DiscountAmount *DiscountAmount `json:"discountAmount" dynamodbav:"discountAmount"`
}
