package inputs

type CreateMemberTask struct {
	TaskIdentifierKey   string    `json:"taskIdentifierKey" validate:"required"`
	MemberIdentifierKey string    `json:"memberIdentifierKey" validate:"required"`
	OrgID               string    `json:"orgId" validate:"required"`
	Status              string    `json:"status" validate:"required"`
	TaskType            string    `json:"taskType" validate:"required"`
	ExecutedAt          int64     `json:"executedAt" validate:"required"`
	Data                *TaskData `json:"data,omitempty"`
}

type TaskData struct {
	StartDate int64 `json:"startDate"`
	EndDate   int64 `json:"endDate"`
}
