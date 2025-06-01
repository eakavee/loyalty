// repositories/export_job_repository.go
package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"time"

	"github.com/oolio-group/dynago"
)

type ExportJobRepository struct{}

var exportJobInstance *ExportJobRepository

func GetExportJobRepository() *ExportJobRepository {
	if exportJobInstance == nil {
		exportJobInstance = &ExportJobRepository{}
	}
	return exportJobInstance
}

func (r *ExportJobRepository) CreateExportJob(ctx context.Context, job *models.ExportJob) error {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", job.OrganizationID))
	sk := dynago.StringValue(fmt.Sprintf("exportjob#%s", job.ID))

	job.Pk = pk.Value
	job.Sk = sk.Value

	return db.PutItem(ctx, pk, sk, job)
}

func (r *ExportJobRepository) GetExportJob(ctx context.Context, orgId, jobId string) (*models.ExportJob, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("exportjob#%s", jobId))

	var job models.ExportJob
	err, found := db.GetItem(ctx, pk, sk, &job)
	if err != nil || !found {
		return nil, err
	}

	return &job, nil
}

func (r *ExportJobRepository) UpdateExportJob(ctx context.Context, job *models.ExportJob) error {
	pk := dynago.StringValue(job.Pk)
	sk := dynago.StringValue(job.Sk)

	job.UpdatedAt = time.Now().UnixMilli()

	return db.PutItem(ctx, pk, sk, job)
}
