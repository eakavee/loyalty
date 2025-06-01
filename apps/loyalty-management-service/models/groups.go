package models

type Group struct {
	BaseModel
	ID          string `json:"id" dynamodbav:"id"`
	Name        string `json:"name" dynamodbav:"name"`
	Type        string `json:"type" dynamodbav:"type"`
	Description string `json:"description" dynamodbav:"description"`
	CreatedAt   int64  `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt" dynamodbav:"updatedAt"`
}
