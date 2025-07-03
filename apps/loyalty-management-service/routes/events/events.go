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
	"oolio/loyalty-management-service/eventbroker"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/routes/members"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"oolio/loyalty-management-service/workers"
	"runtime/debug"
	"time"

	eventsLib "github.com/oolio-group/pkg/eventstreaming/events"

	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const (
	WebhookEventOrderCompleted = "WebhookEvent"
	WebhookEventOrderOnAccount = "WebhookEventOnAccount"
)

func Routes(r chi.Router) {
	r.Post("/{memberId}/order-paid", handlePaidEvent)
	r.Post("/{memberId}/order-on-account", handleOnAccountEvent)
}

func handlePaidEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memberId := chi.URLParam(r, "memberId")

	auditCtx := AuditEventContext{
		MemberID: memberId,
	}

	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberBySingleId(ctx, memberId)
	if err != nil {
		auditErrorEvent(auditCtx, "member_retrieval_failed", nil)

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member's info",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if member == nil {
		slog.Info(fmt.Sprintf("Member with ID %s not found, failing-fast", memberId))
		auditErrorEvent(auditCtx, "member_not_found", nil)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	auditCtx.Member = member
	auditCtx.OrgID = member.GetOrgId()

	if !member.Enrolled || member.Status == constants.INACTIVE {
		auditErrorEvent(auditCtx, "member_inactive_or_unenrolled", map[string]interface{}{
			"memberEnrolled": member.Enrolled,
			"memberStatus":   member.Status,
		})
		w.WriteHeader(http.StatusAccepted)
		return
	}

	programRepo := repositories.GetProgramRepository()

	program, err := programRepo.GetProgram(ctx, member.GetOrgId())
	if err != nil {
		auditErrorEvent(auditCtx, "program_retrieval_failed", nil)

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting program's info",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if program == nil || !program.Enabled {
		auditErrorEvent(auditCtx, "program_not_found_or_disabled", map[string]interface{}{
			"programEnabled": program != nil && program.Enabled,
		})
		w.WriteHeader(http.StatusOK)
		return
	}

	// Update audit context with program info
	auditCtx.Program = program

	memberBal, err := memberRepo.GetMemberBalance(ctx, memberId)
	if err != nil {
		auditErrorEvent(auditCtx, "balance_retrieval_failed", nil)

		render.Render(w, r, models.ErrorMessageResponse{
			Message:    "Error getting member's balance",
			Status:     http.StatusText(http.StatusInternalServerError),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	var order models.Order

	// try rolling back balance on panic
	defer func() {
		if e := recover(); e != nil {
			slog.Error("Panic from event handler:", slog.Any("error", e))
			debug.PrintStack()
			slog.Warn("Rolling back member's balance", slog.String("memberId", memberId), slog.Any("old balance", memberBal))
			if _, err := repositories.GetMemberRepository().UpdateMemberBalance(ctx, memberBal); err != nil {
				slog.Error("Error rolling back balance", slog.Any("error", err))
			}

			auditErrorEvent(auditCtx, "panic_occurred", map[string]interface{}{
				"panicMessage": fmt.Sprintf("%v", e),
			})

			render.Render(w, r, models.ErrorMessageResponse{
				StatusCode: http.StatusInternalServerError,
				Status:     http.StatusText(http.StatusInternalServerError),
				Message:    "Error processing points",
			})
		}
	}()

	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		slog.Error("Failed to decode order payload", "error", err, "memberId", memberId)
		auditErrorEvent(auditCtx, "invalid_payload", nil)

		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid order payload",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	auditCtx.Order = &order
	auditCtx.OrderID = order.Id

	// handling point operations parallelly (allocation/deduction)
	var wg sync.WaitGroup
	// Note: the channels have to be buffered according to the no. of operations (2). Otherwise, unbuffered channels would block the routine
	pointChannel := make(chan int32, 2)
	errorChannel := make(chan error, 2)
	earningDetailsChannel := make(chan []models.EarningDetail, 2)
	redemptionDetailsChannel := make(chan []models.Redemption, 2)

	handlePointAndDetailsOperation(func() (int32, []models.EarningDetail, error) {
		return core.ClaimEarnedPointsAndDetails(ctx, member.GetOrgId(), order, memberId)
	}, pointChannel, earningDetailsChannel, errorChannel, &wg)
	handlePointAndRedeemOperation(func() (int32, []models.Redemption, error) {
		return core.RedeemRewards(ctx, member.GetOrgId(), memberId, order)
	}, pointChannel, redemptionDetailsChannel, errorChannel, &wg)

	wg.Wait()
	close(pointChannel)
	close(errorChannel)
	close(earningDetailsChannel)
	close(redemptionDetailsChannel)

	if len(errorChannel) > 0 {
		var processingErrors []string
		for err := range errorChannel {
			slog.Error("Error processing points:", "error", err)
			processingErrors = append(processingErrors, err.Error())
		}

		auditErrorEvent(auditCtx, "point_processing_failed", map[string]interface{}{
			"processingErrors": processingErrors,
		})

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error processing points",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	var totalPoints int32 = 0
	var redeemedPoints int32 = 0
	var earnedPoints int32 = 0
	for points := range pointChannel {
		if points < 0 {
			redeemedPoints += points
		} else {
			earnedPoints += points
		}
		totalPoints += points
	}

	var earnedDetails = []models.EarningDetail{}
	for details := range earningDetailsChannel {
		if len(details) == 0 {
			continue
		}
		earnedDetails = append(earnedDetails, details...)
	}

	var redeemedDetails = []models.Redemption{}
	for details := range redemptionDetailsChannel {
		if len(details) == 0 {
			continue
		}
		redeemedDetails = append(redeemedDetails, details...)
	}

	remainingPoints := memberBal.AvailableBalance + earnedPoints + redeemedPoints

	var prevAvailableRewards *models.RewardList

	if totalPoints != 0 {
		prevAvailableRewards, err = core.GetAvailableRewards(ctx, member.GetOrgId(), memberId, "")

		if err != nil {
			slog.Error("Error fetching old rewards:", "error", err)
			auditErrorEvent(auditCtx, "reward_fetch_failed", nil)

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "Error fetching old rewards",
				Status:  http.StatusText(http.StatusInternalServerError),
			})
			return
		}

		_, err = memberRepo.IncreaseMemberBalance(ctx, memberId, totalPoints)
		if err != nil {
			slog.Error("Error updating balance:", "error", err)
			auditErrorEvent(auditCtx, "balance_update_failed", map[string]interface{}{
				"totalPoints": totalPoints,
			})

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

	go publishOrderEvent(context.Background(), *member, prevAvailableRewards, order, redeemedPoints, earnedPoints, *memberBal, remainingPoints)

	go core.PersistActivitiesFromCtx(ctx)

	// Audit the successful webhook event processing
	auditSuccessEvent(auditCtx, map[string]interface{}{
		"earnedPoints":    earnedPoints,
		"earnedDetails":   earnedDetails,
		"redeemedPoints":  redeemedPoints,
		"redeemedDetails": redeemedDetails,
		"totalPoints":     totalPoints,
		"remainingPoints": remainingPoints,
		"memberId":        memberId,
		"memberEnrolled":  member.Enrolled,
		"memberStatus":    member.Status,
		"programEnabled":  program.Enabled,
	})

	w.WriteHeader(http.StatusOK)
}

func publishOrderEvent(ctx context.Context, member models.Member, prevAvailableRewards *models.RewardList, order models.Order, redeemedPoints int32, earnedPoints int32, memberBal models.Balance, remainingPoints int32) {
	eb := eventbroker.GetEventBroker()
	if eb == nil {
		slog.Error("Event broker is not initialized")
		return
	}

	slog.Info("Composing data lake order event", "order ID", order.Id, "member ID", member.ID)

	newAvailableRewards, err := core.GetAvailableRewards(ctx, member.GetOrgId(), member.ID, "")
	var unlockedRewards []models.UnlockRewardEvent
	if prevAvailableRewards != nil && err == nil && newAvailableRewards != nil && prevAvailableRewards.AvailableRewards != nil {
		newRewards := core.GetNewlyAvailableRewards(prevAvailableRewards.AvailableRewards, newAvailableRewards.AvailableRewards)
		unlockedAt := time.Now()
		for _, reward := range newRewards {
			eventType := "NONE"
			if reward.EventType != nil {
				eventType = string(*reward.EventType)
			}
			unlockedRewards = append(unlockedRewards, models.UnlockRewardEvent{
				UnlockId:       fmt.Sprintf("%s-%d", reward.ID, unlockedAt.UnixMilli()),
				MemberId:       member.ID,
				RewardId:       reward.ID,
				RewardName:     reward.Name,
				OrganizationId: member.GetOrgId(),
				StoreId:        order.PosLocationId,
				UnlockedAt:     unlockedAt.UTC(),
				RewardType:     reward.RewardType,
				EventType:      eventType,
			})
		}
	}
	positivePoints := -redeemedPoints

	flattenedSurcounts := utils.FlattenOrderSurcounts(order)

	event := models.OrderEvent{
		OrderId:         order.Id,
		StoreId:         order.PosLocationId,
		MemberId:        order.Loyalty.MemberId,
		MemberName:      member.GetFullName(),
		MemberEmail:     member.Email,
		MemberPhone:     member.Phone,
		TotalSales:      float64(order.TotalAfterSurcounts),
		EarnedPoints:    &earnedPoints,
		RedeemedPoints:  &positivePoints,
		StartingPoints:  &memberBal.AvailableBalance,
		CreatedAt:       order.CreatedAt,
		OrganizationId:  order.Organization,
		Loyalty:         order.Loyalty,
		RemainingPoints: &remainingPoints,
		UnlockedRewards: unlockedRewards,
		UpdatedAt:       order.UpdatedAt,
		Source:          order.Source,
		Partner:         order.Partner,
		Surcounts:       flattenedSurcounts,
		AcceptedAt:      order.AcceptedAt,
		DueAt:           order.DueAt,
		DeviceId:        order.DeviceId,
		Type:            order.Type,
	}

	dataBytes, err := json.Marshal(event)
	if err != nil {
		slog.Error("Error serializing order event:", "error", err)
		return
	}
	slog.Info("Publishing data lake order event", slog.Any("event", event))
	orderErr := eb.Publish(context.Background(), eventsLib.Message{
		AggregateId:   fmt.Sprintf("org#%s#order#%s", order.Organization, order.Id),
		AggregateType: workers.GetEventSubjectWithPrefix("Loyalty.orders"),
		Data:          dataBytes,
	})

	if orderErr != nil {
		slog.Error("Error publishing order event:", "error", orderErr)
	}

}

func handleRewardUnlocks(ctx context.Context, member models.Member, prevAvailableRewards models.RewardList) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	memberId := member.ID
	newAvailableRewards, err := core.GetAvailableRewards(ctx, member.GetOrgId(), memberId, "")

	if err != nil {
		slog.Error("Error fetching newly available rewards:", "error", err)
		return
	}

	if newAvailableRewards != nil && prevAvailableRewards.AvailableRewards != nil {
		newRewards := core.GetNewlyAvailableRewards(prevAvailableRewards.AvailableRewards, newAvailableRewards.AvailableRewards)

		if len(newRewards) > 0 {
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

func handlePointAndDetailsOperation(fn func() (int32, []models.EarningDetail, error), pointChannel chan int32, earningDetailsChannel chan []models.EarningDetail, errorChannel chan error, wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		points, earningDetail, err := fn()
		if err != nil {
			errorChannel <- err
		} else {
			pointChannel <- points
			earningDetailsChannel <- earningDetail
		}
	}()
}

func handlePointAndRedeemOperation(fn func() (int32, []models.Redemption, error), pointChannel chan int32, redemptionDetailsChannel chan []models.Redemption, errorChannel chan error, wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		points, redemption, err := fn()
		if err != nil {
			errorChannel <- err
		} else {
			pointChannel <- points
			redemptionDetailsChannel <- redemption
		}
	}()
}

type AuditEventContext struct {
	MemberID string
	OrgID    string
	OrderID  string
	Member   *models.Member
	Program  *models.Program
	Order    *models.Order
	Rules    []models.EarningRule
}

func getEarningRules(ctx context.Context, member *models.Member, order *models.Order) []models.EarningRule {
	if member == nil || order == nil {
		return []models.EarningRule{}
	}

	earningRulesRepo := repositories.GetEarningRuleRepository()
	earningRules, err := earningRulesRepo.GetAllEarningRules(ctx, member.GetOrgId(), order.PosLocationId)
	if err != nil {
		slog.Error("Failed to retrieve earning rules", "error", err, "memberId", member.ID)
		return []models.EarningRule{}
	}
	return earningRules
}

func getRewardRules(ctx context.Context, orgId string) []models.RewardRule {
	rewardRules, err := repositories.GetRewardRuleRepository().GetAllRewardRules(ctx, orgId)
	if err != nil {
		return []models.RewardRule{}
	}
	return rewardRules
}

func auditErrorEvent(ctx AuditEventContext, errorType string, additionalData map[string]interface{}) {
	go func() {
		auditOutcome := map[string]interface{}{
			"error":    errorType,
			"memberId": ctx.MemberID,
			"success":  false,
		}

		if ctx.OrgID != "" {
			auditOutcome["orgId"] = ctx.OrgID
		}

		if ctx.OrderID != "" {
			auditOutcome["orderId"] = ctx.OrderID
		}

		for key, value := range additionalData {
			auditOutcome[key] = value
		}

		var auditRules map[string]interface{}
		if ctx.Program != nil {
			auditRules = map[string]interface{}{
				"program":  ctx.Program,
				"memberId": ctx.MemberID,
			}

			if ctx.OrgID != "" {
				auditRules["redeems"] = getRewardRules(context.Background(), ctx.OrgID)
			}

			auditRules["rules"] = getEarningRules(context.Background(), ctx.Member, ctx.Order)
		}

		if auditErr := utils.AuditWebhookEvent(context.Background(), WebhookEventOrderCompleted, ctx.OrgID, ctx.OrderID, ctx.Order, auditRules, auditOutcome); auditErr != nil {
			slog.Error("Failed to audit event", "error", auditErr, "errorType", errorType, "memberId", ctx.MemberID)
		}
	}()
}

func auditSuccessEvent(ctx AuditEventContext, outcomeData map[string]interface{}) {
	go func() {
		auditRules := map[string]interface{}{
			"program":  ctx.Program,
			"memberId": ctx.MemberID,
		}

		if ctx.OrgID != "" {
			auditRules["redeems"] = getRewardRules(context.Background(), ctx.OrgID)
		}

		auditRules["rules"] = getEarningRules(context.Background(), ctx.Member, ctx.Order)
		if auditErr := utils.AuditWebhookEvent(context.Background(), WebhookEventOrderCompleted, ctx.OrgID, ctx.OrderID, ctx.Order, auditRules, outcomeData); auditErr != nil {
			slog.Error("Failed to audit webhook event", "error", auditErr, "orderId", ctx.OrderID, "memberId", ctx.MemberID)
		}
	}()
}

func auditSuccessOnAccountEvent(ctx AuditEventContext, outcomeData map[string]interface{}) {
	go func() {
		auditRules := map[string]interface{}{
			"program":  ctx.Program,
			"memberId": ctx.MemberID,
		}

		if auditErr := utils.AuditWebhookEvent(context.Background(), WebhookEventOrderOnAccount, ctx.OrgID, ctx.OrderID, ctx.Order, auditRules, outcomeData); auditErr != nil {
			slog.Error("Failed to audit webhook event", "error", auditErr, "orderId", ctx.OrderID, "memberId", ctx.MemberID)
		}
	}()
}
