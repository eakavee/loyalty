package constants

type TaskStatus string

const (
	PENDING     TaskStatus = "PENDING"
	IN_PROGRESS TaskStatus = "IN_PROGRESS"
	CANCELLED   TaskStatus = "CANCELLED"
	COMPLETED   TaskStatus = "COMPLETED"
	FAILED      TaskStatus = "FAILED"
)

type TaskType string

const (
	MEMBER_BIRTHDAY TaskType = "MEMBER_BIRTHDAY"
)
