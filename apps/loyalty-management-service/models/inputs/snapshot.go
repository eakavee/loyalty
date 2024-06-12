package inputs

import "oolio/loyalty-management-service/models"

type EstimateSnapshotInput struct {
	CurrentBalance int32        `json:"currentBalance"`
	Order          models.Order `json:"order"`
}
