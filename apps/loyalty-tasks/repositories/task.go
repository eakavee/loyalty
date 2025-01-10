package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"oolio/loyalty-tasks/constants"
	"oolio/loyalty-tasks/models"
	"strings"
	"time"

	"github.com/oolio-group/dynago"
	"github.com/oolio-group/dynago/pagination"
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

func (r TaskRepository) CreateOrgTask(ctx context.Context, status constants.TaskStatus, taskType constants.TaskType, orgId string) (*models.Task, error) {
	// TODO: Handle the case if the task has already COMPLETED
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

	task := &models.Task{
		Status:             status,
		ExecutionTimestamp: firstTimeOfToday,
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

// FIXME: Get single member task by year-month
func (r TaskRepository) GetMemberBirthdayTask(ctx context.Context, orgId string, memberId string) (*models.Task, error) {
	conditions := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":gs1sk": dynago.StringValue(fmt.Sprintf("%s#member#%s", string(constants.BIRTHDAY), memberId)),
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

// TODO: Remove the function if not used
// func (r TaskRepository) UpdateMemberBirthdayTaskStatus(ctx context.Context, orgId string, memberId string, prevStatus constants.TaskStatus, newStatus constants.TaskStatus) error {
// 	task, err := r.GetMemberBirthdayTask(ctx, orgId, memberId)
// 	if err != nil {
// 		slog.Error("Get member task failed", "error", err)
// 		return err
// 	}

// 	deleteItem := db.WithDeleteItem(task.Pk, task.Sk)

// 	task.Sk = fmt.Sprintf("%s#%s", string(newStatus), strings.ReplaceAll(task.Sk, fmt.Sprintf("%s#", string(prevStatus)), ""))
// 	task.Status = newStatus
// 	putItem := db.WithPutItem(task.Pk, task.Sk, task)

// 	return db.TransactItems(ctx, deleteItem, putItem)
// }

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

func (r TaskRepository) GetPendingTasks(ctx context.Context, cursor string, limit *int32) (*models.CursorPage[models.Task], error) {
	now := time.Now().UnixMilli()

	// Get pending tasks which are ready to be consumed
	condition := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":  dynago.StringValue("TASKS"),
		":sk":  dynago.StringValue(fmt.Sprintf("%s#", constants.PENDING)),
		":now": dynago.NumberValue(now),
	}

	type TaskCursor struct {
		Pk string `dynamodbav:"pk,omitempty"`
		Sk string `dynamodbav:"sk,omitempty"`
	}

	var out []models.Task
	opts := []dynago.QueryOptions{
		dynago.WithFilter("executionTimestamp <= :now"),
	}

	if limit != nil {
		opts = append(opts, dynago.WithLimit(*limit))
	}

	if cursor != "" {
		cursorKey, _ := pagination.Decode[TaskCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[TaskCursor](nextCursor)
	result := &models.CursorPage[models.Task]{
		NextCursor: encodedCursor,
		Items:      out,
	}

	if limit != nil {
		result.Limit = *limit
	}

	return result, nil
}
