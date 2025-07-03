package events

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func handleOnAccountEvent(w http.ResponseWriter, r *http.Request) {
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
	auditCtx.Program = program

	var order models.Order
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

	// handling point operations parallel (allocation/deduction)
	var wg sync.WaitGroup
	// Note: the channels have to be buffered according to the no. of operations (2). Otherwise, unbuffered channels would block the routine
	errorChannel := make(chan error, 2)
	redemptionDetailsChannel := make(chan []models.Redemption, 2)

	handlePointAndMemberRedeemOperation(func() (int32, []models.Redemption, error) {
		return core.RedeemSignUpRewards(ctx, member.GetOrgId(), memberId, order)
	}, redemptionDetailsChannel, errorChannel, &wg)

	wg.Wait()
	close(errorChannel)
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

	var redeemedDetails = []models.Redemption{}
	for details := range redemptionDetailsChannel {
		if len(details) == 0 {
			continue
		}
		redeemedDetails = append(redeemedDetails, details...)
	}

	go core.PersistActivitiesFromCtx(ctx)

	// Audit the successful webhook event processing
	auditSuccessOnAccountEvent(auditCtx, map[string]interface{}{
		"redeemedDetails": redeemedDetails,
		"memberId":        memberId,
		"memberEnrolled":  member.Enrolled,
		"memberStatus":    member.Status,
		"programEnabled":  program.Enabled,
	})

	w.WriteHeader(http.StatusOK)
}

func handlePointAndMemberRedeemOperation(fn func() (int32, []models.Redemption, error), redemptionDetailsChannel chan []models.Redemption, errorChannel chan error, wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, redemption, err := fn()
		if err != nil {
			errorChannel <- err
		} else {
			redemptionDetailsChannel <- redemption
		}
	}()
}
