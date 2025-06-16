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

type EarningDetail struct {
	Rule   *EarningRule `json:"rule" dynamodbav:"rule"`
	Points int32        `json:"points" dynamodbav:"points"`
}
