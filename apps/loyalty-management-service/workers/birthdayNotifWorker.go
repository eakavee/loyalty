package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/notifications"
	"oolio/loyalty-management-service/repositories"
	"os"

	eventstreaming "github.com/oolio-group/pkg/eventstreaming/events"
)

func SendBirthdayNotificationWorker(ctx context.Context, event eventstreaming.EventEnvelope) error {
	// Get OrgId and MemberId from event data
	slog.Info(fmt.Sprintf("SendBirthdayNotificationWorker received event data %s", string(event.EventData)))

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
	memberId := eventData.MemberId

	if orgId == "" || memberId == nil {
		return nil
	}

	orgRepo := repositories.GetProgramRepository()
	taskRepo := repositories.GetTaskRepository()
	memberIdentifierKey := fmt.Sprintf("%s#member#%s#%s", constants.MEMBER_BIRTHDAY, "BIRTHDAY_NOTIFICATION", *memberId)

	// Update org birthday task status to IN_PROGRESS
	updateTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.PENDING, constants.IN_PROGRESS)
	if updateTaskError != nil {
		slog.Error("Update member birthday task status failed", "error", updateTaskError)
		return nil
	}

	org, err := orgRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Get program failed", "error", err)
		return err
	}

	if org == nil || !org.Enabled {
		slog.Info("Organization not found or not active", "orgId", orgId)
		// Update member task status to CANCELLED
		updateTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.IN_PROGRESS, constants.CANCELLED)
		if updateTaskError != nil {
			slog.Error("Update FAILED member birthday task status error", "error", updateTaskError)
			return updateTaskError
		}

		return nil
	}

	rewardRepo := repositories.GetRewardRuleRepository()
	rewardRules, err := rewardRepo.GetRewardRuleByType(ctx, orgId, constants.BIRTHDAY)
	if err != nil {
		slog.Error(fmt.Sprintf("Get birthday reward rule of org id %s failed", orgId), "error", err)
		return err
	}

	if len(rewardRules) > 0 {
		// Check member email is existing and DOB is in the birthday range
		memberRepo := repositories.GetMemberRepository()
		member, err := memberRepo.GetMemberById(ctx, orgId, *memberId)
		if err != nil {
			slog.Error("Get member failed", "error", err)
			return err
		}

		if member == nil || member.Email == "" || member.DOB == nil {
			slog.Error("Member email or DOB is missing", "memberId", *memberId)
			// Update member task status to CANCELLED
			updateTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.IN_PROGRESS, constants.CANCELLED)
			if updateTaskError != nil {
				slog.Error("Update FAILED member birthday task status error", "error", updateTaskError)
				return updateTaskError
			}

			return nil
		}

		// Send birthday email to member
		payload := models.BirthdayPayload{
			Program: models.ProgramRewards{
				Name:    org.Name,
				Rewards: []string{},
			},
			Member: models.MemberForBirthday{
				ID:        member.Code,
				Email:     member.Email,
				FirstName: member.FirstName,
				LastName:  member.LastName,
			},
		}

		if org.PageSlug != nil {
			memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")

			if len(memberAppUrl) > 0 {
				payload.RewardUrl = fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *org.PageSlug, member.ID)
			}
		}

		if org.Logo != nil && *org.Logo != "" {
			payload.Program.Logo = org.Logo
		}

		slog.Info("Sending birthday email with ", "payload", payload)
		if err := notifications.TriggerNovuWorkflow(ctx, notifications.BIRTHDAY, member.ID, member.Email, member.Phone, payload); err != nil {
			slog.Error("Error triggering Novu For Birthday", "error", err)
			return err
		}
	}

	// Update member task status to COMPLETED
	slog.Info("COMPLETING member birthday task", "orgId", orgId, "memberId", memberId)
	updateCompletedTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.IN_PROGRESS, constants.COMPLETED)
	if updateCompletedTaskError != nil {
		slog.Error("Update COMPLETED member birthday task status error", "error", updateCompletedTaskError)
	}

	// success
	return nil
}
