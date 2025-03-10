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

				slog.Info("Number of pending tasks to be processed", "tasks", len(tasks.Items))

				for _, task := range tasks.Items {
					orgId := task.GetOrgId()
					// TODO: Improve performance by publishing tasks to NATS asynchronously
					// Update status task to IN_PROGRESS
					if task.Gs1pk != nil && fmt.Sprintf("org#%s", orgId) == *task.Gs1pk {
						if strings.HasPrefix(*task.Gs1sk, fmt.Sprintf("%s#org#%s", constants.MEMBER_BIRTHDAY, orgId)) {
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
								AggregateType: utils.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_scan_member"),
								EventType:     events.EventType(1),
								Data:          dataBytes,
							})

							if err != nil {
								slog.Error("Publish org birthday task to NATS failed", "error", err)
								continue
							}

						} else if strings.HasPrefix(*task.Gs1sk, fmt.Sprintf("%s#member#", constants.MEMBER_BIRTHDAY)) {
							// Member task level
							var aggregateType string
							var aggregateId string
							var memberId string

							switch {
							case strings.HasPrefix(*task.Gs1sk, fmt.Sprintf("%s#member#%s#", constants.MEMBER_BIRTHDAY, "BIRTHDAY_NOTIFICATION")):
								aggregateType = utils.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_notification")
								memberId = strings.ReplaceAll(*task.Gs1sk, fmt.Sprintf("%s#member#%s#", constants.MEMBER_BIRTHDAY, "BIRTHDAY_NOTIFICATION"), "")
								aggregateId = fmt.Sprintf("org#%s#member#%s#%s#birthday", orgId, "BIRTHDAY_NOTIFICATION", memberId)
							case strings.HasPrefix(*task.Gs1sk, fmt.Sprintf("%s#member#%s#", constants.MEMBER_BIRTHDAY, "BIRTHDAY_UNLOCK")):
								memberId = strings.ReplaceAll(*task.Gs1sk, fmt.Sprintf("%s#member#%s#", constants.MEMBER_BIRTHDAY, "BIRTHDAY_UNLOCK"), "")
								aggregateType = utils.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_unlock")
								aggregateId = fmt.Sprintf("org#%s#member#%s#%s#birthday", orgId, "BIRTHDAY_UNLOCK", memberId)
							default:
								continue
							}

							// Member task event data
							eventData := messages.EventData{
								OrgId:    orgId,
								MemberId: &memberId,
								BirthdayRange: &messages.BirthdayRange{
									Start: task.Data.StartDate,
									End:   task.Data.EndDate,
								},
							}

							dataBytes, err := json.Marshal(eventData)
							if err != nil {
								return err
							}

							// Publish member task to NATS
							birthdayRewardErr := eb.Publish(context.Background(), events.Message{
								AggregateId:   aggregateId,
								AggregateType: aggregateType,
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
