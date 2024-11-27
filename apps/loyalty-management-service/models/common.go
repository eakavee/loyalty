package models

// DateRange represents a range of dates.
type DateRange struct {
	StartDate *int64 `json:"startDate" dynamodbav:"startDate,omitempty"`
	EndDate   *int64 `json:"endDate" dynamodbav:"endDate,omitempty"`
}
