package googlewallets

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Get("/members/{memberId}/pass", generatePass)
	router.Post("/callback", processPassCallback)
}

func generatePass(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Error getting program", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if program == nil || !program.Enabled || program.PageSlug == nil || *program.PageSlug == "" {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program not found or not enabled",
			Status:  http.StatusText(http.StatusNotFound),
		})
		return
	}

	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		slog.Error("Error getting member", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Member with ID '%s' not found", memberId),
		})
		return
	}

	token, err := services.GenerateGooglePass(ctx, program, member)
	if err != nil {
		slog.Error("Error generating pass", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error generating pass",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	render.JSON(w, r, map[string]string{
		"url": fmt.Sprintf("https://pay.google.com/gp/v/save/%s", *token),
	})

}

func processPassCallback(w http.ResponseWriter, r *http.Request) {
	var callbackOptions inputs.GooglePassCallbackInput
	err := json.NewDecoder(r.Body).Decode(&callbackOptions)
	if err != nil {
		slog.Error("Google Pass Request", "Error reading request body", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error reading request body",
		})
		return
	}

	var signedMessage inputs.GooglePassSignedMessage
	if err := json.Unmarshal([]byte(callbackOptions.SignedMessage), &signedMessage); err != nil {
		slog.Error("Google Pass Request", "Error reading signedMessage", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error  reading signedMessage",
		})
		return
	}

	// TODO: Analyze request and authorize token
	orgId := signedMessage.GetOrgId()
	memberId := signedMessage.GetMemberId()

	// Check for registration/removing pass
	googPassRepo := repositories.GetGooglePassRepository()
	ctx := r.Context()
	if signedMessage.EventType == "del" {
		removePassError := googPassRepo.RemoveMemberPass(ctx, orgId, memberId)

		if removePassError != nil {
			slog.Error("Error removing pass", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "Error removing pass",
			})
			return
		}

		analyticsService, err := analytics.NewAnalyticsService()
		if err != nil {
			slog.Error("Analytics unavailable:", "error", err)
		}

		// Track google wallet pass remove event
		if err := analyticsService.TrackEvent(memberId, analytics.EVENT_GOOGLE_WALLET_REMOVED, orgId, nil); err != nil {
			slog.Error("Error tracking google wallet pass remove event", "error", err)
		}
	}

	now := time.Now().UnixMilli()
	if signedMessage.EventType == "save" {
		_, error := googPassRepo.CreateMemberPass(ctx, orgId, memberId, models.GooglePass{
			ClassId:   signedMessage.ClassId,
			ObjectId:  signedMessage.ObjectId,
			UpdatedAt: now,
			CreatedAt: now,
		})

		if error != nil {
			slog.Error("Error adding pass", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "Error adding pass",
			})
			return
		}

		analyticsService, err := analytics.NewAnalyticsService()
		if err != nil {
			slog.Error("Analytics unavailable:", "error", err)
		}

		// Track google wallet pass download event
		if err := analyticsService.TrackEvent(memberId, analytics.EVENT_GOOGLE_WALLET_DOWNLOAD, orgId, nil); err != nil {
			slog.Error("Error tracking google wallet pass download event", "error", err)
		}
	}
}
