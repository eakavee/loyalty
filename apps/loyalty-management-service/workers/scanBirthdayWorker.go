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
	slog.Info(fmt.Sprintf("received event data %s", string(event.EventData)))

	// TODO: Move struct to a separate file
	type BirthdayRange struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}

	type EventData struct {
		OrgId         string         `json:"org_id"`
		MemberId      *string        `json:"member_id,omitempty"`
		EventType     string         `json:"event_type"`
		BirthdayRange *BirthdayRange `json:"birthday_range,omitempty"`
	}

	var eventData EventData

	err := json.Unmarshal([]byte(event.EventData), &eventData)
	if err != nil {
		slog.Error("Could not unmarshal event data", "error", err)
		return err
	}

	orgId := eventData.OrgId
	// start := eventData.BirthdayRange.Start
	// end := eventData.BirthdayRange.End

	orgRepo := repositories.GetProgramRepository()
	memberRepo := repositories.GetMemberRepository()
	taskRepo := repositories.GetTaskRepository()

	// Update org birthday task status to IN_PROGRESS
	updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.PENDING, constants.IN_PROGRESS)
	if updateTaskError != nil {
		slog.Error("Update member birthday task status failed", "error", updateTaskError)
		return nil
	}

	org, err := orgRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Get program failed", "error", err)
		// Re-try if something went wrong during query to get program
		updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.IN_PROGRESS, constants.PENDING)
		if updateTaskError != nil {
			slog.Error("Re-try PENDING org birthday task status failed", "error", updateTaskError)
		}
		return err
	}

	if org == nil || !org.Enabled {
		slog.Info("Organization not found or not active", "orgId", orgId)
		updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.IN_PROGRESS, constants.FAILED)
		if updateTaskError != nil {
			slog.Error("Update FAILED member birthday task status error", "error", updateTaskError)
		}

		return updateTaskError
	}

	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, getRewardError := rewardRepo.GetRewardRuleByType(ctx, orgId, constants.BIRTHDAY)
	if getRewardError != nil {
		slog.Error(fmt.Sprintf("Get birthday reward rule of org id %s failed", orgId), "error", getRewardError)
		// Re-try if something went wrong during query to get reward rule
		updateTaskError := taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.IN_PROGRESS, constants.PENDING)
		if updateTaskError != nil {
			slog.Error("Re-try PENDING org birthday task status failed", "error", updateTaskError)
		}

		return nil
	}

	// Enough condition to enable birthday reward, now we can proceed to unlock reward and create birthday tasks for members
	if len(rewardRules) > 0 {
		rewardRule := rewardRules[0]
		slog.Info("Unlocking birthday reward for members", "rewardRule", rewardRule)

		var nextCursor string
		memberRewardRepo := repositories.GetMemberRewardRepository()

		// Get the current time
		currentTime := time.Now()

		for {
			// TODO: enhancement a query to return all member with birthday within the range
			members, err := memberRepo.GetMemberListWithBirthday(ctx, orgId, nextCursor, 9999, "")
			if err != nil {
				slog.Error("Get member list failed", "error", err)
				break
			}

			if members == nil || len(members.Items) == 0 {
				break // No more members
			}

			memberRewards := []inputs.CreateMemberReward{}
			memberTasks := []inputs.CreateMemberTask{}

			slog.Info("Looping through members", "number", len(members.Items))
			for _, member := range members.Items {
				// Check member birthday is within range
				dobTime := time.UnixMilli(*member.DOB)
				registeredTime := time.UnixMilli(member.CreatedAt)

				unlockRewardDate := time.Date(
					currentTime.Year(),
					currentTime.Month(),
					dobTime.Day(), // Use the day from dobTime
					0,
					0,
					0,
					0,
					time.UTC,
				)

				if dobTime.Month() == currentTime.Month() && registeredTime.Year() != currentTime.Year() && registeredTime.Month() != currentTime.Month() { // Unlock reward to members have birthday in current month (but not registered in current month)
					// Build member rewards
					memberRewards = append(memberRewards, inputs.CreateMemberReward{
						MemberID:     member.ID,
						RewardRuleID: rewardRule.ID,
					})

					// Adjust for the previous day
					unlockRewardDate = unlockRewardDate.AddDate(0, 0, -1)

					// Set the time to 23:00 UTC (9AM UTC+10 next day)
					birthdayExecutedAt := time.Date(
						unlockRewardDate.Year(),
						unlockRewardDate.Month(),
						unlockRewardDate.Day(),
						23,
						0,
						0,
						0,
						time.UTC,
					)

					// Build list of member tasks
					memberTasks = append(memberTasks, inputs.CreateMemberTask{
						OrgID:              orgId,
						MemberID:           member.ID,
						Status:             string(constants.PENDING),
						TaskType:           string(constants.MEMBER_BIRTHDAY),
						ExecutionTimestamp: birthdayExecutedAt.UnixMilli(),
					})
				}

			}

			if len(memberRewards) > 0 {
				// Unlock reward for all members
				slog.Info("Unlocking member birthday", "number", len(memberRewards))
				unlockRewardError := memberRewardRepo.BatchCreateMembersReward(ctx, memberRewards)
				if unlockRewardError != nil {
					slog.Error("Unlock reward failed", "error", unlockRewardError)
				} else {
					slog.Info("Creating member birthday task", "number", len(memberTasks))
					createMemberTaskError := taskRepo.BatchCreateMemberTasks(ctx, memberTasks) // Task to send birthday email
					if createMemberTaskError != nil {
						slog.Error("Create member birthday tasks failed", "error", createMemberTaskError)
					}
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
