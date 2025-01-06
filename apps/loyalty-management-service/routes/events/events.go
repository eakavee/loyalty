package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/routes/members"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(r chi.Router) {
	r.Post("/{memberId}/order-paid", handlePaidEvent)
}

func handlePaidEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memberId := chi.URLParam(r, "memberId")

	memberRepo := repositories.GetMemberRepository()

	member, err := memberRepo.GetMemberBySingleId(ctx, memberId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member's info",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if member == nil {
		slog.Info(fmt.Sprintf("Member with ID %s not found, failing-fast", memberId))
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if !member.Enrolled || member.Status == constants.INACTIVE {
		// member is not active, or not enrolled, gracefully stop the point allocation
		w.WriteHeader(http.StatusAccepted)
		return
	}

	programRepo := repositories.GetProgramRepository()

	program, err := programRepo.GetProgram(ctx, member.GetOrgId())
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting program's info",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if program == nil || !program.Enabled {
		// program is not enabled, gracefully stop the point allocation
		w.WriteHeader(http.StatusOK)
		return
	}

	var order models.Order
	json.NewDecoder(r.Body).Decode(&order)
	// handling point operations parallelly (allocation/deduction)
	var wg sync.WaitGroup
	// Note: the channels have to be buffered according to the no. of operations (2). Otherwise, unbuffered channels would block the routine
	pointChannel := make(chan int32, 2)
	errorChannel := make(chan error, 2)

	handlePointOperation(func() (int32, error) {
		return core.ClaimEarnedPoints(ctx, member.GetOrgId(), order, memberId)
	}, pointChannel, errorChannel, &wg)
	handlePointOperation(func() (int32, error) {
		return core.RedeemRewards(ctx, member.GetOrgId(), memberId, order)
	}, pointChannel, errorChannel, &wg)

	wg.Wait()
	close(pointChannel)
	close(errorChannel)

	if len(errorChannel) > 0 {
		for err := range errorChannel {
			slog.Error("Error processing points:", "error", err)
		}
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error processing points",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	var totalPoints int32 = 0
	for points := range pointChannel {
		totalPoints += points
	}

	if totalPoints != 0 {
		prevAvailableRewards, err := core.GetAvailableRewards(ctx, member.GetOrgId(), memberId, "")

		if err != nil {
			slog.Error("Error fetching old rewards:", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "Error fetching old rewards",
				Status:  http.StatusText(http.StatusInternalServerError),
			})
		}

		_, err = memberRepo.IncreaseMemberBalance(ctx, memberId, totalPoints)
		if err != nil {
			slog.Error("Error updating balance:", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "Error updating balance",
				Status:  http.StatusText(http.StatusInternalServerError),
			})
			return
		}

		analyticsService, err := analytics.NewAnalyticsService()
		if err != nil {
			slog.Error("Analytics unavailable:", "error", err)
		}
		// Track daily activity event
		if err := analyticsService.TrackEvent(member, analytics.EVENT_DAILY_ACTIVITY, member.GetOrgId(), nil); err != nil {
			slog.Error("Error tracking daily loyalty activity", "error", err)
		}

		go services.PushPassUpdates(context.Background(), *member)
		go services.UpdateExistingGooglePass(context.Background(), *program, *member)
		go handleRewardUnlocks(context.Background(), *member, *prevAvailableRewards)
	}
	go core.PersistActivitiesFromCtx(ctx)

	w.WriteHeader(http.StatusOK)
}

func handleRewardUnlocks(ctx context.Context, member models.Member, prevAvailableRewards models.RewardList) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	memberRewardRepo := repositories.GetMemberRewardRepository()
	memberId := member.ID
	newAvailableRewards, err := core.GetAvailableRewards(ctx, member.GetOrgId(), memberId, "")

	if err != nil {
		slog.Error("Error fetching newly available rewards:", "error", err)
		return
	}

	if newAvailableRewards != nil && prevAvailableRewards.AvailableRewards != nil {
		newRewards := core.GetNewlyAvailableRewards(prevAvailableRewards.AvailableRewards, newAvailableRewards.AvailableRewards)

		if len(newRewards) > 0 {
			members.CreateRewardsForMember(ctx, memberRewardRepo, memberId, newRewards)

			rewardNames := utils.Map(newRewards, func(reward models.RewardRule) string { return reward.Name })

			ctx = core.EnsureActivitiesCtx(ctx)

			for _, reward := range newRewards {
				activity := models.Activity{
					Action: string(constants.UNLOCK_REWARD),
					Payload: &models.RewardPayload{
						AppliedReward: models.AppliedReward{
							Reward: reward,
						},
					},
				}

				err := core.BatchActivityToCtx(ctx, member.GetOrgId(), memberId, "", activity)
				if err != nil {
					slog.Error("Error creating unlock reward activity when updating balance:", "error", err)
				}
			}

			members.SendUnlockRewardNotifications(ctx, member.GetOrgId(), member, rewardNames)
			go core.PersistActivitiesFromCtx(ctx)
		}
	}
}

func handlePointOperation(fn func() (int32, error), pointChannel chan int32, errorChannel chan error, wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		points, err := fn()
		if err != nil {
			errorChannel <- err
		} else {
			pointChannel <- points
		}
	}()
}
