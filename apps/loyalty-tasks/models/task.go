package models

import (
	"oolio/loyalty-tasks/constants"
	"strings"
)

type Task struct {
	BaseModel
	Status             constants.TaskStatus `json:"status" dynamodbav:"status"`
	ExecutionTimestamp int64                `json:"executionTimestamp" dynamodbav:"executionTimestamp"`
	Data               *TaskData            `json:"data,omitempty" dynamodbav:"data,omitempty"`
}

type TaskData struct {
	StartDate int64 `json:"startDate" dynamodbav:"startDate,omitempty"`
	EndDate   int64 `json:"endDate" dynamodbav:"endDate,omitempty"`
}

func (t Task) GetOrgId() string {
	return strings.ReplaceAll(*t.Gs1pk, "org#", "")
}
