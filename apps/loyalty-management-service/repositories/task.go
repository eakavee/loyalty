package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"strings"

	"github.com/oolio-group/dynago"
)

type TaskRepository struct {
}

var taskInstance *TaskRepository

func GetTaskRepository() *TaskRepository {
	if taskInstance == nil {
		taskInstance = &TaskRepository{}
	}
	return taskInstance
}

func (r TaskRepository) CreateMemberTask(ctx context.Context, status constants.TaskStatus, taskType constants.TaskType, orgId string, memberId string, executionTimestamp int64) (*models.Task, error) {
	// Set the time to execute task
	pk := dynago.StringValue("TASKS")
	sk := dynago.StringValue(fmt.Sprintf("%s#%d", string(status), executionTimestamp))

	task := &models.Task{
		Status:             status,
		ExecutionTimestamp: executionTimestamp,
	}

	gs1pk := fmt.Sprintf("org#%s", orgId)
	gs1sk := fmt.Sprintf("%s#member#%s", string(taskType), memberId)
	indices := models.BaseModel{
		Gs1pk: &gs1pk,
		Gs1sk: &gs1sk,
	}

	task.BaseModel = indices

	if err := db.PutItem(ctx, pk, sk, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (r TaskRepository) BatchCreateMemberTasks(ctx context.Context, memberTasks []inputs.CreateMemberTask) error {

	items := make([]dynago.AttributeRecord, len(memberTasks))

	for i, t := range memberTasks {
		items[i] = map[string]dynago.Attribute{
			"pk":                 dynago.StringValue("TASKS"),
			"sk":                 dynago.StringValue(fmt.Sprintf("%s#%d", string(t.Status), t.ExecutionTimestamp)),
			"gs1pk":              dynago.StringValue(fmt.Sprintf("org#%s", t.OrgID)),
			"gs1sk":              dynago.StringValue(fmt.Sprintf("%s#member#%s", t.TaskType, t.MemberID)),
			"status":             dynago.StringValue(t.Status),
			"executionTimestamp": dynago.NumberValue(t.ExecutionTimestamp),
		}
	}

	return db.BatchWriteItems(ctx, items)
}

func (r TaskRepository) GetOrgTask(ctx context.Context, orgId string, taskType constants.TaskType) (*models.Task, error) {
	conditions := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":gs1sk": dynago.StringValue(fmt.Sprintf("%s#org#%s", string(taskType), orgId)),
	}
	var out []models.Task
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(1),
	}
	_, err := db.Query(ctx, conditions, values, &out, opts...)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}

	return &out[0], nil
}

func (r TaskRepository) UpdateOrgTaskStatus(ctx context.Context, taskType constants.TaskType, orgId string, prevStatus constants.TaskStatus, newStatus constants.TaskStatus) error {
	task, err := r.GetOrgTask(ctx, orgId, taskType)
	if err != nil {
		slog.Error("Get org task failed", "error", err)
		return err
	}

	deleteItem := db.WithDeleteItem(task.Pk, task.Sk)

	task.Sk = fmt.Sprintf("%s#%s", string(newStatus), strings.ReplaceAll(task.Sk, fmt.Sprintf("%s#", string(prevStatus)), ""))
	task.Status = newStatus
	putItem := db.WithPutItem(task.Pk, task.Sk, task)

	return db.TransactItems(ctx, deleteItem, putItem)
}

func (r TaskRepository) GetMemberBirthdayTask(ctx context.Context, orgId string, memberId string, taskType constants.TaskType) (*models.Task, error) {
	// TODO: Filter by the month
	conditions := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":gs1sk": dynago.StringValue(fmt.Sprintf("%s#member#%s", string(taskType), memberId)),
	}
	var out []models.Task
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(1),
	}
	_, err := db.Query(ctx, conditions, values, &out, opts...)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}

	return &out[0], nil
}

func (r TaskRepository) UpdateMemberTaskStatus(ctx context.Context, taskType constants.TaskType, orgId string, memberId string, prevStatus constants.TaskStatus, newStatus constants.TaskStatus) error {
	task, err := r.GetMemberBirthdayTask(ctx, orgId, memberId, taskType)
	if err != nil {
		slog.Error("Get org task failed", "error", err)
		return err
	}

	deleteItem := db.WithDeleteItem(task.Pk, task.Sk)

	task.Sk = fmt.Sprintf("%s#%s", string(newStatus), strings.ReplaceAll(task.Sk, fmt.Sprintf("%s#", string(prevStatus)), ""))
	task.Status = newStatus
	putItem := db.WithPutItem(task.Pk, task.Sk, task)

	return db.TransactItems(ctx, deleteItem, putItem)
}
