package models

import "oolio/loyalty-tasks/constants"

type RewardRule struct {
	BaseModel
	ID        string                     `json:"id" dynamodbav:"id"`
	Name      string                     `json:"name" dynamodbav:"name"`
	EventType *constants.RewardEventType `json:"eventType" dynamodbav:"eventType,omitempty"`
	IsActive  bool                       `json:"isActive" dynamodbav:"isActive"`
	Expiry    *DateRange                 `json:"expiry" dynamodbav:"expiry,omitempty"`
}

// DateRange represents a range of dates.
type DateRange struct {
	StartDate *int64 `json:"startDate" dynamodbav:"startDate,omitempty"`
	EndDate   *int64 `json:"endDate" dynamodbav:"endDate,omitempty"`
}
