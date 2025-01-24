package inputs

import (
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
)

type CreateRewardRuleInput struct {
	Name                  string                  `json:"name" validate:"required"`
	RewardType            string                  `json:"rewardType" validate:"required,oneof=DISCOUNT_ENTIRE_SALE DISCOUNT_PRODUCT DISCOUNT_CATEGORY FREE_ITEM"`
	Payload               any                     `json:"payload" validate:"required"`
	Locations             []string                `json:"locations" validate:"required,min=1,dive,min=1"`
	MaximumDiscount       *float32                `json:"maximumDiscount" validate:"omitempty,min=0"`
	PointsRequired        *int32                  `json:"pointsRequired" validate:"required_if=EventType NONE"`
	Description           string                  `json:"description,omitempty" validate:"required"`
	EventType             *constants.MemberReward `json:"eventType,omitempty" validate:"omitempty,required,oneof=SIGN_UP BIRTHDAY NONE"`
	IsActive              bool                    `json:"isActive" validate:"required"`
	MaxRedemptionPerOrder *int16                  `json:"maxRedemptionPerOrder,omitempty" validate:"omitempty"`
	MinimumSpend          *float32                `json:"minimumSpend,omitempty" validate:"omitempty"`
	Expiry                *models.ExpiryOption    `json:"expiry,omitempty" validate:"omitempty"`
}

type UpdateRewardRuleInput struct {
	Name                  string                  `json:"name,omitempty"`
	RewardType            string                  `json:"rewardType,omitempty" validate:"oneof=DISCOUNT_ENTIRE_SALE DISCOUNT_PRODUCT DISCOUNT_CATEGORY FREE_ITEM"`
	Payload               any                     `json:"payload,omitempty"`
	Locations             []string                `json:"locations" validate:"omitempty,dive,min=1"`
	MaximumDiscount       *float32                `json:"maximumDiscount,omitempty" validate:"omitempty,min=0"`
	PointsRequired        *int32                  `json:"pointsRequired" validate:"required_if=EventType NONE"`
	Description           string                  `json:"description,omitempty" validate:"required"`
	EventType             *constants.MemberReward `json:"eventType"`
	IsActive              bool                    `json:"isActive"`
	MaxRedemptionPerOrder *int16                  `json:"maxRedemptionPerOrder,omitempty" validate:"omitempty"`
	MinimumSpend          *float32                `json:"minimumSpend,omitempty" validate:"omitempty"`
	Expiry                *models.ExpiryOption    `json:"expiry,omitempty" validate:"omitempty"`
}

type DiscountAmount struct {
	Type   string  `json:"type" dynamodbav:"type" validate:"oneof=PERCENTAGE FLAT"`
	Amount float32 `json:"amount" dynamodbav:"amount" validate:"required,gt=0"`
}

type DiscountEntireSalePayload struct {
	DiscountAmount DiscountAmount `json:"discountAmount" dynamodbav:"discountAmount"`
}

type ApplicableRewardItems struct {
	ApplicableItems []RewardItem   `json:"applicableItems" dynamodbav:"applicableItems" validate:"required,dive"`
	DiscountAmount  DiscountAmount `json:"discountAmount" dynamodbav:"discountAmount" validate:"required"`
}

type RewardItem struct {
	RefId          string          `json:"refId" dynamodbav:"refId" validate:"required"`
	Type           string          `json:"type" dynamodbav:"type" validate:"required,oneof=PRODUCT CATEGORY"`
	DiscountAmount *DiscountAmount `json:"discountAmount,omitempty" dynamodbav:"discountAmount,omitempty"`
}
