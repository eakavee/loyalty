package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"strings"
	"time"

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

func (r TaskRepository) CreateMemberTask(ctx context.Context, status constants.TaskStatus, taskType constants.TaskType, orgId string, memberId string, executedAt int64) (*models.Task, error) {
	// Set the time to execute task
	pk := dynago.StringValue("TASKS")
	sk := dynago.StringValue(fmt.Sprintf("%s#%d#member#%s", string(status), executedAt, memberId))

	task := &models.Task{
		Status:     status,
		ExecutedAt: executedAt,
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
			"pk":         dynago.StringValue("TASKS"),
			"sk":         dynago.StringValue(fmt.Sprintf("%s#%d#member#%s", string(t.Status), t.ExecutedAt, t.MemberID)),
			"gs1pk":      dynago.StringValue(fmt.Sprintf("org#%s", t.OrgID)),
			"gs1sk":      dynago.StringValue(fmt.Sprintf("%s#member#%s", t.TaskType, t.MemberID)),
			"status":     dynago.StringValue(t.Status),
			"executedAt": dynago.NumberValue(t.ExecutedAt),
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

func (r TaskRepository) CreateOrgTask(ctx context.Context, status constants.TaskStatus, taskType constants.TaskType, orgId string) (*models.Task, error) {
	now := time.Now()
	year, month, day := now.Year(), now.Month(), now.Day()
	// Calculate value for the start of today
	firstTimeOfToday := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).UnixMilli()
	// Calculate the first day of the next month
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	// Calculate the end of the next month by setting day to zero of the month after next
	endOfNextMonth := time.Date(year, month+2, 0, 23, 59, 59, 999, time.UTC).UnixMilli()

	pk := dynago.StringValue("TASKS")
	sk := dynago.StringValue(fmt.Sprintf("%s#%d#org#%s", string(status), firstTimeOfToday, orgId))

	// TODO: Handle the case if the task has already COMPLETED,...

	task := &models.Task{
		Status:     status,
		ExecutedAt: firstTimeOfToday,
		Data: &models.TaskData{
			StartDate: firstOfNextMonth, // 1st day of next month
			EndDate:   endOfNextMonth,   // end of the next month
		},
	}

	gs1pk := fmt.Sprintf("org#%s", orgId)
	gs1sk := fmt.Sprintf("%s#org#%s", string(taskType), orgId)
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

func (r TaskRepository) UpdateOrgTaskStatus(ctx context.Context, taskType constants.TaskType, orgId string, prevStatus constants.TaskStatus, newStatus constants.TaskStatus) error {
	task, err := r.GetOrgTask(ctx, orgId, taskType)
	if err != nil {
		slog.Error("Get org task failed", "error", err)
		return err
	}

	if task == nil || task.Status != prevStatus {
		slog.Info("Org task not found or changed", "task", task.Sk)
		return nil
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

	if task == nil || task.Status != prevStatus {
		slog.Info("Member task not found or change", "task", task.Sk)
		return nil
	}

	deleteItem := db.WithDeleteItem(task.Pk, task.Sk)

	task.Sk = fmt.Sprintf("%s#%s", string(newStatus), strings.ReplaceAll(task.Sk, fmt.Sprintf("%s#", string(prevStatus)), ""))
	task.Status = newStatus
	putItem := db.WithPutItem(task.Pk, task.Sk, task)

	return db.TransactItems(ctx, deleteItem, putItem)
}
