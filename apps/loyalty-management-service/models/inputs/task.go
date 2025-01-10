package inputs

type CreateMemberTask struct {
	OrgID      string `json:"orgId" dynamodbav:"orgId" validate:"required"`
	MemberID   string `json:"memberId" dynamodbav:"memberId" validate:"required"`
	Status     string `json:"status" dynamodbav:"status" validate:"required"`
	TaskType   string `json:"taskType" dynamodbav:"taskType" validate:"required"`
	ExecutedAt int64  `json:"executedAt" dynamodbav:"executedAt" validate:"required"`
}
