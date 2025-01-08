package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"oolio/loyalty-tasks/constants"
	"oolio/loyalty-tasks/models"
	"oolio/loyalty-tasks/models/messages"
	"oolio/loyalty-tasks/repositories"
	"oolio/loyalty-tasks/utils"
	"os"
	"strings"

	"github.com/oolio-group/pkg/eventstreaming"
	"github.com/oolio-group/pkg/eventstreaming/events"
	"github.com/oolio-group/pkg/eventstreaming/nats"

	"github.com/peterbourgon/ff/v4"
)

func TaskScanCmd(rootFlags *ff.FlagSet) *ff.Command {
	taskScanCmd := &ff.Command{
		Name:      "taskscan",
		Usage:     "loyalty taskscan",
		ShortHelp: "Scan all tasks and publish messages to NATS",
		Flags:     ff.NewFlagSet("taskscan").SetParent(rootFlags),
		Exec: func(ctx context.Context, args []string) error {
			taskRepo := repositories.GetTaskRepository()
			var tasks *models.CursorPage[models.Task]
			var err error
			var nextCursor string

			eb, err := eventInit("Loyalty")
			if err != nil {
				slog.Error("Could not initialize event broker", "error", err)
				return nil
			}

			for {
				tasks, err = taskRepo.GetPendingTasks(ctx, nextCursor, nil)
				if err != nil {
					slog.Error("Get tasks failed", "error", err)
					break
				}

				if tasks == nil || len(tasks.Items) == 0 {
					break // No more tasks
				}
				slog.Info("Number of Tasks will be executed", "tasks", len(tasks.Items))

				for _, task := range tasks.Items {
					orgId := task.GetOrgId()
					// TODO: Improve performance by publishing tasks to NATS asynchronously
					// Update status task to IN_PROGRESS
					if task.Gs1pk != nil && fmt.Sprintf("org#%s", orgId) == *task.Gs1pk {
						if fmt.Sprintf("%s#%s", constants.MEMBER_BIRTHDAY, *task.Gs1pk) == *task.Gs1sk {
							// Org task level
							eventData := messages.EventData{
								OrgId: orgId,
								BirthdayRange: &messages.BirthdayRange{
									Start: int64(task.Data.StartDate),
									End:   int64(task.Data.EndDate),
								},
							}

							dataBytes, err := json.Marshal(eventData)
							if err != nil {
								return err
							}

							// Publish org task to NATS
							err = eb.Publish(context.Background(), events.Message{
								AggregateId:   fmt.Sprintf("org#%s#birthdayreward", orgId),
								AggregateType: utils.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_unlock"),
								EventType:     events.EventType(1),
								Data:          dataBytes,
							})

							if err != nil {
								slog.Error("Publish org birthday task to NATS failed", "error", err)
								continue
							}

							updateStatusErr := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.PENDING, constants.IN_PROGRESS)
							if updateStatusErr != nil {
								slog.Error("Update org birthday task status failed", "error", updateStatusErr)
								continue
							}

						} else if strings.HasPrefix(*task.Gs1sk, fmt.Sprintf("%s#member#", constants.MEMBER_BIRTHDAY)) {
							// Member task level
							memberId := strings.ReplaceAll(*task.Gs1sk, fmt.Sprintf("%s#member#", constants.MEMBER_BIRTHDAY), "")

							// Member task event data
							eventData := messages.EventData{
								OrgId:    orgId,
								MemberId: &memberId,
							}

							dataBytes, err := json.Marshal(eventData)
							if err != nil {
								return err
							}

							// Publish member task to NATS
							birthdayRewardErr := eb.Publish(context.Background(), events.Message{
								AggregateId:   fmt.Sprintf("org#%s#member#%s#birthday", orgId, memberId),
								AggregateType: utils.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_notification"),
								EventType:     events.EventType(1),
								Data:          dataBytes,
							})

							if birthdayRewardErr != nil {
								slog.Error("Publish member birthday reward task to NATS failed", "error", birthdayRewardErr)
								continue
							}
						}

					}

				}

				// Update nextCursor from the fetched data
				nextCursor = tasks.NextCursor

				if nextCursor == "" {
					break // No more pages
				}
			}

			return nil
		},
	}

	return taskScanCmd
}

func eventInit(producer string) (eventstreaming.EventBroker, error) {
	eb := nats.NewBroker(slog.Default(), []string{os.Getenv("EVENT_BROKER_URL")})

	err := eb.Init(producer)
	if err != nil {
		return nil, err
	}

	return eb, nil
}
