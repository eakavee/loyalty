package models

type ExportJobStatus string

const (
	ExportJobStatusPending    ExportJobStatus = "PENDING"
	ExportJobStatusProcessing ExportJobStatus = "PROCESSING"
	ExportJobStatusCompleted  ExportJobStatus = "COMPLETED"
	ExportJobStatusFailed     ExportJobStatus = "FAILED"
)

type ExportFilters struct {
	Groups       []string `dynamodbav:"groups,omitempty" json:"groups,omitempty"`
	CustomerType *string  `dynamodbav:"customerType,omitempty" json:"customerType,omitempty"`
}

type ExportEvent struct {
	JobID               string
	OrganizationId      string
	Groups              *[]string
	CustomerType        *string
	MarketingSubscriber *bool
	EnrollmentSource    *string
}

type ExportJob struct {
	BaseModel
	ID             string          `dynamodbav:"id" json:"id"`
	OrganizationID string          `dynamodbav:"organizationId" json:"organizationId"`
	Status         ExportJobStatus `dynamodbav:"status" json:"status"`
	FileURL        *string         `dynamodbav:"fileUrl,omitempty" json:"fileUrl,omitempty"`
	CreatedAt      int64           `dynamodbav:"createdAt" json:"createdAt"`
	UpdatedAt      int64           `dynamodbav:"updatedAt" json:"updatedAt"`
	CompletedAt    *int64          `dynamodbav:"completedAt,omitempty" json:"completedAt,omitempty"`
}
