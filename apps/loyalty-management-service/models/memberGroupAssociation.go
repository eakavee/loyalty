package models

type MemberGroupAssociation struct {
	BaseModel
	MemberID  string `json:"memberId" dynamodbav:"memberId"`
	GroupID   string `json:"groupId" dynamodbav:"groupId"`
	CreatedAt int64  `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt int64  `json:"updatedAt" dynamodbav:"updatedAt"`
}
