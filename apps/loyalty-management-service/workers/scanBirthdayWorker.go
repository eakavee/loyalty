package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"time"

	eventstreaming "github.com/oolio-group/pkg/eventstreaming/events"
)

/**
 * ScanMemberBirthdayWorker is a worker that listens to the event stream and processes the birthday event
 * to create tasks for members with birthday within the range from the specific organization.
 */
func ScanMemberBirthdayWorker(ctx context.Context, event eventstreaming.EventEnvelope) error {
	slog.Info(fmt.Sprintf("ScanMemberBirthdayWorker received event data %s", string(event.EventData)))

	// TODO: Move struct to a separate file
	type BirthdayRange struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}

	type EventData struct {
		OrgId         string         `json:"org_id"`
		MemberId      *string        `json:"member_id,omitempty"`
		BirthdayRange *BirthdayRange `json:"birthday_range,omitempty"`
	}

	var eventData EventData

	err := json.Unmarshal([]byte(event.EventData), &eventData)
	if err != nil {
		slog.Error("Could not unmarshal event data", "error", err)
		return err
	}

	orgId := eventData.OrgId
	orgRepo := repositories.GetProgramRepository()
	memberRepo := repositories.GetMemberRepository()
	taskRepo := repositories.GetTaskRepository()

	// Update org birthday task status to IN_PROGRESS
	updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.PENDING, constants.IN_PROGRESS)
	if updateTaskError != nil {
		slog.Error("Update member birthday task status failed", "error", updateTaskError)
		return updateTaskError
	}

	org, err := orgRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Get program failed", "error", err)
		return err
	}

	if org == nil || !org.Enabled {
		slog.Info("Organization not found or not active", "orgId", orgId)
		updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.IN_PROGRESS, constants.FAILED)
		if updateTaskError != nil {
			slog.Error("Update FAILED member birthday task status error", "error", updateTaskError)
			return updateTaskError
		}

		return nil
	}

	startDateInUTC := time.UnixMilli(eventData.BirthdayRange.Start)
	endDateInUTC := time.UnixMilli(eventData.BirthdayRange.End)

	// Convert to end of date in org timezone. Hardcode Sydney time for now
	orgTzLocation, err := time.LoadLocation("Australia/Sydney") // TODO: Get org timezone
	if err != nil {
		fmt.Println("Error loading location:", err)
		return err
	}

	startDateYear, startDateMonth, startDateDay := startDateInUTC.Date()
	startDateHour, startDateMin, startDateSec := startDateInUTC.Clock()
	endDateYear, endDateMonth, endDateDay := endDateInUTC.Date()
	endDateHour, endDateMin, endDateSec := endDateInUTC.Clock()

	startDateInOrgTz := time.Date(startDateYear, startDateMonth, startDateDay, startDateHour, startDateMin, startDateSec, startDateInUTC.Nanosecond(), orgTzLocation)
	endDateInOrgTz := time.Date(endDateYear, endDateMonth, endDateDay, endDateHour, endDateMin, endDateSec, endDateInUTC.Nanosecond(), orgTzLocation)

	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, getRewardError := rewardRepo.GetRewardRuleByType(ctx, orgId, constants.BIRTHDAY)
	if getRewardError != nil {
		slog.Error(fmt.Sprintf("Get birthday reward rule of org id %s failed", orgId), "error", getRewardError)
		return getRewardError
	}
	// Enough condition to enable birthday reward, now we can proceed to unlock reward and create birthday tasks for members
	if len(rewardRules) > 0 {
		rewardRule := rewardRules[0]
		slog.Info("Unlocking birthday reward for members", "rewardRule", rewardRule)

		var nextCursor string

		// Get the current time
		currentTime := time.Now()

		for {
			// TODO: enhancement a query to return all member with birthday within the range
			members, err := memberRepo.GetMemberListWithBirthday(ctx, orgId, nextCursor, 9999, "")
			slog.Info("Number of members which need to be considered create pending task", "count", len(members.Items))
			if err != nil {
				slog.Error("Get member list failed", "error", err)
				// FIXME: this break is very problematic, it means the rest of the list will not be processed
				return err
			}

			if members == nil || len(members.Items) == 0 {
				break // No more members
			}

			memberTasks := []inputs.CreateMemberTask{}

			for _, member := range members.Items {
				// Check member birthday is within range
				dobTime := time.UnixMilli(*member.DOB)
				registeredTime := time.UnixMilli(member.CreatedAt)

				// Unlock reward to members have birthday in current month (but not registered in current month of this year)
				if dobTime.Month() == endDateInUTC.Month() && (registeredTime.Year() != endDateInUTC.Year() || registeredTime.Month() != endDateInUTC.Month()) {
					// Build list of member tasks to unlock reward and send the email
					memberTasks = append(memberTasks, inputs.CreateMemberTask{
						OrgID:               orgId,
						TaskIdentifierKey:   fmt.Sprintf("%s#%d#member#%s#%s", string(constants.PENDING), startDateInUTC.UnixMilli(), "BIRTHDAY_UNLOCK", member.ID),
						MemberIdentifierKey: fmt.Sprintf("%s#member#%s#%s", constants.MEMBER_BIRTHDAY, "BIRTHDAY_UNLOCK", member.ID),
						Status:              string(constants.PENDING),
						TaskType:            string(constants.MEMBER_BIRTHDAY),
						ExecutedAt:          currentTime.UnixMilli(),
						Data: &inputs.TaskData{
							StartDate: startDateInOrgTz.UnixMilli(),
							EndDate:   endDateInOrgTz.UnixMilli(),
						},
					})

					// Build list of member tasks to Send birthday notifications (only to members with birthdays today or in the future)
					if dobTime.Month() > currentTime.Month() || dobTime.Day() >= currentTime.Day() {
						birthdayNotifDate := time.Date(
							endDateInUTC.Year(),
							dobTime.Month(),
							dobTime.Day(), // Use the day from dobTime
							0,             // TODO: Consider the time to send happy birthday email
							0,
							0,
							0,
							time.UTC, // TODO: Convert to org timezone
						)

						memberTasks = append(memberTasks, inputs.CreateMemberTask{
							OrgID:               orgId,
							TaskIdentifierKey:   fmt.Sprintf("%s#%d#member#%s#%s", string(constants.PENDING), birthdayNotifDate.UnixMilli(), "BIRTHDAY_NOTIFICATION", member.ID),
							MemberIdentifierKey: fmt.Sprintf("%s#member#%s#%s", constants.MEMBER_BIRTHDAY, "BIRTHDAY_NOTIFICATION", member.ID),
							Status:              string(constants.PENDING),
							TaskType:            string(constants.MEMBER_BIRTHDAY),
							ExecutedAt:          birthdayNotifDate.UnixMilli(),
							Data: &inputs.TaskData{
								StartDate: birthdayNotifDate.UnixMilli(),
								EndDate:   birthdayNotifDate.UnixMilli(),
							},
						})
					}
				}

			}

			slog.Info("Number of member tasks to create", "count", len(memberTasks))
			if len(memberTasks) > 0 {
				createMemberTaskError := taskRepo.BatchCreateMemberTasks(ctx, memberTasks) // Task to send birthday email
				if createMemberTaskError != nil {
					slog.Error("Create member birthday tasks failed", "error", createMemberTaskError)
					// FIXME: attempt retry should this happen
					return createMemberTaskError
				}
			}

			// Update nextCursor from the fetched data
			nextCursor = members.NextCursor

			if nextCursor == "" {
				break // No more pages
			}
		}
	}

	// Update org task status to COMPLETED
	slog.Info("COMPLETING org birthday tasks", "orgId", orgId)
	updateCompletedTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.IN_PROGRESS, constants.COMPLETED)
	if updateCompletedTaskError != nil {
		slog.Error("Update COMPLETED member birthday task status failed", "error", updateCompletedTaskError)
		return updateCompletedTaskError
	}

	// success
	return nil
}
