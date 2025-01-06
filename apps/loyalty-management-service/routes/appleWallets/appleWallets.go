package applewallets

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Get("/pass", generatePass)
	// TODO: authorization
	router.Post("/devices/{deviceLibraryIdentifier}/registrations/{passTypeIdentifier}/{serialNumber}", registerPass)
	router.Delete("/devices/{deviceLibraryIdentifier}/registrations/{passTypeIdentifier}/{serialNumber}", unregisterPass)
	router.Get("/devices/{deviceLibraryIdentifier}/registrations/{passTypeIdentifier}", getUpdatedPasses)
	router.Get("/passes/{passTypeIdentifier}/{serialNumber}", generatePass) // TODO: use personalized params
	router.Post("/log", logRequest)
}

func logRequest(w http.ResponseWriter, r *http.Request) {
	// Read the body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("Apple Pass Request", "Error reading request body", err)
		return
	}

	// Log the body
	slog.Info("Apple Pass Request", "info", string(body))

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

	passTypeIdentifier := chi.URLParam(r, "passTypeIdentifier")
	serialNumber := chi.URLParam(r, "serialNumber")
	if len(passTypeIdentifier) > 0 && len(serialNumber) > 0 {
		passRepo := repositories.GetApplePassRepository()
		pass, err := passRepo.GetPassByTypeAndSerial(ctx, orgId, memberId, passTypeIdentifier, serialNumber)
		if err != nil {
			slog.Error("Error getting pass", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "Error getting pass",
				Status:  http.StatusText(http.StatusInternalServerError),
			})
			return
		}
		// add last-modified header
		w.Header().Add("last-modified", time.UnixMilli(pass.UpdatedAt).Format(http.TimeFormat))
	}

	passZip, err := services.CreateSignedAndZippedPassArchive(ctx, w, r, program, member)
	if err != nil {
		slog.Error("Error generating pass", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error generating pass",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	w.Header().Set("Content-Type", "application/vnd.apple.pkpass")
	w.Header().Set("Content-Disposition", "attachment; filename=pass.pkpass")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(passZip)))
	w.Write(passZip)
}

func registerPass(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	memberRepo := repositories.GetMemberRepository()

	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		slog.Error("Error looking up member", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up member",
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Member not found",
		})
		return
	}

	passType := chi.URLParam(r, "passTypeIdentifier")
	serial := chi.URLParam(r, "serialNumber")

	passRepo := repositories.GetApplePassRepository()
	pass, err := passRepo.GetPassByTypeAndSerial(ctx, orgId, memberId, passType, serial)
	if err != nil {
		slog.Error("Error looking up pass", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up pass",
		})
		return
	}
	now := time.Now().UnixMilli()
	if pass == nil {
		// create pass if not exists
		pass, err = passRepo.CreatePass(ctx, orgId, memberId, models.ApplePass{
			PassTypeIdentifier: passType,
			SerialNumber:       serial,
			UpdatedAt:          now,
		})
		if err != nil {
			slog.Error("Error creating pass", "error", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "Error creating pass",
			})
			return
		}
	}

	deviceId := chi.URLParam(r, "deviceLibraryIdentifier")
	authHeader := r.Header.Get("Authorization")
	authToken := strings.ReplaceAll(authHeader, "ApplePass ", "")
	var pushTokenInput inputs.PushTokenInput
	json.NewDecoder(r.Body).Decode(&pushTokenInput)
	_, err = passRepo.CreateDevice(ctx, orgId, memberId, models.ApplePassDevice{
		DeviceLibraryIdentifier: deviceId,
		PushToken:               pushTokenInput.PushToken,
		AuthenticationToken:     authToken,
		LinkedPass:              []string{pass.SerialNumber},
	})
	if err != nil {
		slog.Error("Error creating device", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error creating device",
		})
		return
	}
	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", err)
	}
	// Track apple wallet pass download event
	if err := analyticsService.TrackEvent(member, analytics.EVENT_APPLE_WALLET_DOWNLOAD, orgId, nil); err != nil {
		slog.Error("Error tracking apple wallet pass download event", "error", err)
	}
	w.WriteHeader(http.StatusCreated)
}

func unregisterPass(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	memberRepo := repositories.GetMemberRepository()

	member, err := memberRepo.GetMemberByIdIncludeDeleted(ctx, orgId, memberId)
	if err != nil {
		slog.Error("Error looking up member", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up member",
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Member not found",
		})
		return
	}

	// TODO: consider to remove the pass afterward or not (not neccessary atm)

	passRepo := repositories.GetApplePassRepository()

	deviceId := chi.URLParam(r, "deviceLibraryIdentifier")
	device, err := passRepo.GetDeviceById(ctx, orgId, memberId, deviceId)
	if err != nil {
		slog.Error("Error looking up device", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up device",
		})
		return
	}
	if device == nil {
		// if device is nil somehow, gracefully return without doing anything further
		return
	}

	err = passRepo.RemoveDevice(ctx, orgId, memberId, deviceId)
	if err != nil {
		slog.Error("Error removing device", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error removing device",
		})
		return
	}

	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", err)
	}
	// Track apple wallet pass remove event
	if err := analyticsService.TrackEvent(member, analytics.EVENT_APPLE_WALLET_REMOVED, orgId, nil); err != nil {
		slog.Error("Error tracking apple wallet pass remove event", "error", err)
	}

}

func getUpdatedPasses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	memberRepo := repositories.GetMemberRepository()

	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		slog.Error("Error looking up member", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up member",
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Member not found",
		})
		return
	}

	passesUpdatedSince := r.URL.Query().Get("passesUpdatedSince")
	passType := chi.URLParam(r, "passTypeIdentifier")
	slog.Info("Getting updated passes", "since", passesUpdatedSince, "type", passType, "orgId", orgId, "memberId", memberId)

	var updatedSince int64 = 0
	if len(passesUpdatedSince) > 0 {
		if unixMilli, err := strconv.ParseInt(passesUpdatedSince, 10, 64); err == nil && unixMilli > 0 {
			updatedSince = unixMilli
		}
	}

	passRepo := repositories.GetApplePassRepository()
	passes, err := passRepo.GetPassByLastUpdate(ctx, orgId, memberId, passType, updatedSince)
	if err != nil {
		slog.Error("Error looking up passes", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error looking up passes",
		})
		return
	}

	if len(passes) == 0 {
		// return 204 if no passes got updated
		w.WriteHeader(http.StatusNoContent)
		return
	}

	lastUpdated := utils.MaxBy(passes, func(element models.ApplePass) float64 { return float64(element.UpdatedAt) })
	render.JSON(w, r, models.SerialNumbers{
		SerialNumbers: utils.Map(passes, func(pass models.ApplePass) string { return pass.SerialNumber }),
		LastUpdated:   fmt.Sprintf("%.0f", *lastUpdated),
	})
}
