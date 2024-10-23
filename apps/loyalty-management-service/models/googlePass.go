package models

import "strings"

type GooglePass struct {
	BaseModel
	ClassId   string `json:"classId" dynamodbav:"classId"`
	ObjectId  string `json:"objectId" dynamodbav:"objectId"`
	CreatedAt int64  `json:"CreatedAt" dynamodbav:"CreatedAt"`
	UpdatedAt int64  `json:"updatedAt" dynamodbav:"updatedAt"`
}

func (m GooglePass) GetIssuerId() string {
	return strings.ReplaceAll(*m.Gs1pk, "googleissuer#", "")
}
