package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/eventbroker"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/notifications"
	"oolio/loyalty-management-service/repositories"
	"os"
	"time"

	eventLib "github.com/oolio-group/pkg/eventstreaming/events"
)

func UnlockBirthdayRewardWorker(ctx context.Context, event eventLib.EventEnvelope) error {
	// Get OrgId and MemberId from event data
	slog.Info(fmt.Sprintf("UnlockBirthdayRewardWorker received event data %s", string(event.EventData)))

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
	memberIdentifierKey := fmt.Sprintf("%s#member#%s#%s", constants.MEMBER_BIRTHDAY, "BIRTHDAY_UNLOCK", *memberId)

	// Update org birthday task status to IN_PROGRESS
	slog.Info("Update member unlock reward task to IN_PROGRESS", "memberId", *memberId)
	updateTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.PENDING, constants.IN_PROGRESS)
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

		if member == nil {
			slog.Error("Member is not available", "memberId", *memberId)
			// Update member task status to FAILED
			updateTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.IN_PROGRESS, constants.FAILED)
			if updateTaskError != nil {
				slog.Error("Update FAILED member birthday task status error", "error", updateTaskError)
				return updateTaskError
			}

			return nil
		}

		// Unlock birthday reward to member
		rewardRule := rewardRules[0]
		memberRewardRepo := repositories.GetMemberRewardRepository()
		slog.Info("Unlocking birthday reward", "orgId", orgId, "memberId", member.ID, "rewardRuleId", rewardRule.ID)

		input := inputs.CreateMemberReward{
			MemberID:     member.ID,
			RewardRuleID: rewardRule.ID,
		}

		var durationStr string
		if rewardRule.Expiry != nil && rewardRule.Expiry.DynamicOption != nil {
			// Expire on dynamic option
			switch *rewardRule.Expiry.DynamicOption {
			default: // default and BIRTHDAY_MONTH
				// Expiry on the end of the birthday range (org timezone)
				input.ExpiresAt = &eventData.BirthdayRange.End

				durationStr = "month"
			case "BIRTHDAY_DATE":
				// On the birthday
				dobTime := time.UnixMilli(*member.DOB)
				currentYear := time.Now().Year()

				awardedAtTime := time.Date(currentYear, dobTime.Month(), dobTime.Day(), dobTime.Hour(), dobTime.Minute(), dobTime.Second(), dobTime.Nanosecond(), dobTime.Location()).UnixMilli()
				birthdayEndTime := dobTime.Add(24*time.Hour - 1*time.Nanosecond)
				expiresAtTime := time.Date(currentYear, birthdayEndTime.Month(), birthdayEndTime.Day(), birthdayEndTime.Hour(), birthdayEndTime.Minute(), birthdayEndTime.Second(), birthdayEndTime.Nanosecond(), dobTime.Location()).UnixMilli()

				input.AwardedAt = &awardedAtTime
				input.ExpiresAt = &expiresAtTime

				durationStr = "date"
			}
		}
		_, error := memberRewardRepo.CreateMemberReward(ctx, input)

		if error != nil {
			slog.Error("Create member reward failed", "member", member.ID, "rewardrule", rewardRule.ID)
			return error
		}

		memberActivity := models.Activity{
			Action: string(constants.UNLOCK_REWARD),
			Payload: &models.RewardPayload{
				AppliedReward: models.AppliedReward{
					Reward: rewardRule,
				},
			},
		}

		err = core.MemberActivities(ctx, orgId, member.ID, "", memberActivity)
		if err != nil {
			slog.Error("Error creating member activity", "error", err)
			return err
		}

		if eb := eventbroker.GetEventBroker(); eb != nil {
			// Publish reward unlock event
			unlockedAt := time.Now()
			eventType := "NONE"
			if rewardRule.EventType != nil {
				eventType = string(*rewardRule.EventType)
			}
			unlockedRewards := []models.UnlockRewardEvent{
				{
					UnlockId:       fmt.Sprintf("%s-%d", rewardRule.ID, unlockedAt.UnixMilli()),
					MemberId:       member.ID,
					RewardId:       rewardRule.ID,
					RewardName:     rewardRule.Name,
					OrganizationId: member.GetOrgId(),
					UnlockedAt:     unlockedAt.UTC(),
					RewardType:     rewardRule.RewardType,
					EventType:      eventType,
				},
			}

			event := models.OrderEvent{
				MemberId:        member.ID,
				MemberName:      member.GetFullName(),
				MemberEmail:     member.Email,
				MemberPhone:     member.Phone,
				OrganizationId:  member.GetOrgId(),
				UnlockedRewards: unlockedRewards,
			}

			dataBytes, err := json.Marshal(event)
			if err != nil {
				slog.Error("Error serializing order event:", "error", err)
			} else {
				orderErr := eb.Publish(context.Background(), eventLib.Message{
					AggregateId:   fmt.Sprintf("org#%s#member#%s#unlock#%s", member.GetOrgId(), member.ID, rewardRule.ID),
					AggregateType: GetEventSubjectWithPrefix("Loyalty.orders"),
					Data:          dataBytes,
				})

				if orderErr != nil {
					slog.Error("Error publishing order event:", "error", orderErr)
				}
			}
		}

		if member.Email != "" {
			// Send birthday email to member
			payload := models.UnlockBirthdayPayload{
				BirthdayPayload: models.BirthdayPayload{Program: models.ProgramRewards{
					Name: org.Name,
				},
					Member: models.MemberForBirthday{
						ID:        member.Code,
						Email:     member.Email,
						FirstName: member.FirstName,
						LastName:  member.LastName,
					}},
				BirthdayMsg: fmt.Sprintf("Here’s a special birthday reward for you! You can redeem it anytime during your birthday %s. Thank you for being a valued member!", durationStr),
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

			slog.Info("Sending unlock birthday email with", "payload", payload)
			if err := notifications.TriggerNovuWorkflow(ctx, notifications.UNLOCK_BIRTHDAY_REWARD, member.ID, member.Email, member.Phone, payload); err != nil {
				slog.Error("Error triggering Novu For unlocking Birthday reward", "error", err)
			}
		}
	}

	// Update member task status to COMPLETED
	slog.Info("COMPLETING unlock member birthday task", "orgId", orgId, "memberId", *memberId)
	updateCompletedTaskError := taskRepo.UpdateMemberBirthdayTaskStatus(ctx, orgId, memberIdentifierKey, constants.IN_PROGRESS, constants.COMPLETED)
	if updateCompletedTaskError != nil {
		slog.Error("Update COMPLETED unlock member birthday task status error", "error", updateCompletedTaskError)
	}

	// success
	return nil
}
