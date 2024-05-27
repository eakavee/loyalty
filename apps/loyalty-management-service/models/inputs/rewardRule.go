package inputs

type CreateRewardRuleInput struct {
	Name            string   `json:"name" dynamodbav:"name" validate:"required"`
	RewardType      string   `json:"rewardType" dynamodbav:"rewardType" validate:"required,oneof=DISCOUNT_ENTIRE_SALE DISCOUNT_PRODUCT DISCOUNT_CATEGORY FREE_ITEM"`
	Payload         any      `json:"payload" dynamodbav:"payload" validate:"required"`
	Locations       []string `json:"locations" dynamodbav:"locations" validate:"required,min=1,dive,min=1"`
	MaximumDiscount *float32 `json:"maximumDiscount" dynamodbav:"maximumDiscount" validate:"omitempty,min=0"`
	PointsRequired  int32    `json:"pointsRequired" dynamodbav:"pointsRequired" validate:"required,min=1"`
}

type UpdateRewardRuleInput struct {
	Name            string   `json:"name,omitempty" dynamodbav:"name"`
	RewardType      string   `json:"rewardType,omitempty" dynamodbav:"rewardType" validate:"oneof=DISCOUNT_ENTIRE_SALE DISCOUNT_PRODUCT DISCOUNT_CATEGORY FREE_ITEM"`
	Payload         any      `json:"payload,omitempty" dynamodbav:"payload"`
	Locations       []string `json:"locations" dynamodbav:"locations" validate:"omitempty,dive,min=1"`
	MaximumDiscount *float32 `json:"maximumDiscount,omitempty" dynamodbav:"maximumDiscount" validate:"omitempty,min=0"`
	PointsRequired  int32    `json:"pointsRequired" dynamodbav:"pointsRequired" validate:"omitempty,min=1"`
}

type DiscountAmount struct {
	DiscountType string  `json:"type" dynamodbav:"type" validate:"oneof=PERCENTAGE AMOUNT"`
	Amount       float32 `json:"amount" dynamodbav:"amount" validate:"required,min=1"`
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
