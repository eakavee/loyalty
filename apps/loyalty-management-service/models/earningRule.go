package models

type EarningRule struct {
	BaseModel
	ID           string   `json:"id" dynamodbav:"id"`
	Name         string   `json:"name" dynamodbav:"name"`
	EarnBy       string   `json:"earnBy" dynamodbav:"earnBy"`
	PointsEarned *int16   `json:"pointsEarned" dynamodbav:"pointsEarned"`
	Locations    []string `json:"locations" dynamodbav:"locations"`
	Payload      any      `json:"payload" dynamodbav:"payload"`
}

type EarnableItem struct {
	RefId        string `json:"refId" dynamodbav:"refId"`
	Type         string `json:"type" dynamodbav:"type"`
	PointsEarned *int   `json:"pointsEarned" dynamodbav:"pointsEarned,omitempty"`
}

type LoyaltyEarningItem struct {
	Items  EarnableItem `json:"item" dynamodbav:"item"`
	Points int32        `json:"points" dynamodbav:"points"`
}

type EarningDetail struct {
	Rule   *EarningRule         `json:"rule" dynamodbav:"rule"`
	Points int32                `json:"points" dynamodbav:"points"`
	Items  []LoyaltyEarningItem `json:"items,omitempty" dynamodbav:"items,omitempty"`
}
