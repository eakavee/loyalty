package inputs

// TODO: Enhance typesafety for payload

type CreateEarningRuleInput struct {
	Name         string   `json:"name" dynamodbav:"name" validate:"required"`
	EarnBy       string   `json:"earnBy" dynamodbav:"earnBy" validate:"oneof=AMOUNT_SPENT PRODUCT_PURCHASE CATEGORY_PURCHASE"`
	PointsEarned *int16   `json:"pointsEarned" dynamodbav:"pointsEarned" validate:"omitempty,min=1"`
	Locations    []string `json:"locations" dynamodbav:"locations" validate:"required,min=1,dive,min=1"`
	Payload      any      `json:"payload" dynamodbav:"payload" validate:"required"`
}

type UpdateEarningRuleInput struct {
	Name         string   `json:"name,omitempty" dynamodbav:"name"`
	EarnBy       string   `json:"earnBy,omitempty" dynamodbav:"earnBy" validate:"oneof=AMOUNT_SPENT PRODUCT_PURCHASE CATEGORY_PURCHASE"`
	PointsEarned *int16   `json:"pointsEarned" dynamodbav:"pointsEarned" validate:"omitempty,min=1"`
	Locations    []string `json:"locations,omitempty" dynamodbav:"locations" validate:"dive,min=1"`
	Payload      any      `json:"payload,omitempty" dynamodbav:"payload"`
}

type AmountSpent struct {
	AmountSpent             float32 `json:"amountSpent" dynamodbav:"amountSpent" validate:"gt=0"`
	IncludeTaxInAmountSpent bool    `json:"includeTaxInAmountSpent" dynamodbav:"includeTaxInAmountSpent"`
}

type ApplicableItem struct {
	ApplicableItems []EarnableItem `json:"applicableItems" dynamodbav:"applicableItems" validate:"required,dive"`
}

type EarnableItem struct {
	RefId        string `json:"refId" dynamodbav:"refId" validate:"required"`
	Type         string `json:"type" dynamodbav:"type" validate:"required,oneof=PRODUCT CATEGORY"`
	PointsEarned *int   `json:"pointsEarned" dynamodbav:"pointsEarned" validate:"omitempty,min=1"`
}
