package rewardrules

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/eventbroker"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"oolio/loyalty-management-service/workers"
	"strconv"

	eventsLib "github.com/oolio-group/pkg/eventstreaming/events"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Get("/", getRewardRules)
	router.Post("/", createRewardRules)
	router.Patch("/{ruleId}", updateRewardRules)
	router.Delete("/{ruleId}", deleteRewardRules)
	router.Get("/event-based", getEventBasedRewardRules)
}

func getRewardRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	cursor := r.URL.Query().Get("cursor")
	limit := int32(20)

	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}
	repo := repositories.GetRewardRuleRepository()

	rewardRules, err := repo.GetRewardRules(ctx, orgId, cursor, limit)
	if err != nil {
		log.Printf("Error getting reward rules: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, rewardRules)
}

func getEventBasedRewardRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	repo := repositories.GetRewardRuleRepository()
	rewardRules, err := repo.GetEventBasedRewardRules(ctx, orgId)
	if err != nil {
		slog.Error("Error getting event based reward rule", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, rewardRules)
}

func createRewardRules(w http.ResponseWriter, r *http.Request) {
	var input inputs.CreateRewardRuleInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error while getting program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if program == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Program for org does not exist",
		})
		return
	}

	repo := repositories.GetRewardRuleRepository()
	payload, payloadValErr, err := utils.TransformPayload(input.RewardType, input.Payload)
	if err != nil {
		log.Printf("Error while transforming payload: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if payloadValErr != nil {
		log.Printf("Invalid Payload: %s", payloadValErr)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, payloadValErr)
		return
	}
	input.Payload = payload
	rewardRules, err := repo.CreateRewardRule(ctx, orgId, input)

	if input.EventType != nil && *input.EventType == constants.BIRTHDAY {
		// Create org birthday task
		taskRepo := repositories.GetTaskRepository()
		taskRepo.CreateOrgTask(ctx, constants.PENDING, constants.MEMBER_BIRTHDAY, orgId)
		slog.Info("Create org birthday task to new birthday reward", "org", orgId)
	}

	if err != nil {
		log.Printf("Error creating reward rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	go triggerRewardUpload(orgId, *rewardRules, false)

	render.JSON(w, r, rewardRules)
}

func updateRewardRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	ruleId := chi.URLParam(r, "ruleId")
	var input inputs.UpdateRewardRuleInput

	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}
	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error while getting program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if program == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Program for org does not exist",
		})
		return
	}
	repo := repositories.GetRewardRuleRepository()
	rewardRule, err := repo.GetRewardRuleById(ctx, orgId, ruleId)

	if err != nil {
		log.Printf("Error getting reward rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if rewardRule == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid reward rule ID",
		})
		return
	}
	payload, payloadValErr, err := utils.TransformPayload(input.RewardType, input.Payload)
	if err != nil {
		log.Printf("Error while transforming payload: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if payloadValErr != nil {
		log.Printf("Invalid Payload: %s", payloadValErr)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, payloadValErr)
		return
	}
	input.Payload = payload

	currentRewardRuleActivated := rewardRule.IsActive
	_, err = repo.UpdateRewardRule(ctx, rewardRule, input)

	if input.EventType != nil && *input.EventType == constants.BIRTHDAY {
		taskRepo := repositories.GetTaskRepository()
		slog.Info("Check reward rule and update task", "rewardRule", rewardRule, "input", input, "currentRewardRuleActivated", currentRewardRuleActivated)
		if !currentRewardRuleActivated && input.IsActive {
			// Create org birthday task when re-active birthday reward
			slog.Info("Create org birthday task when enable birthday reward", "org", orgId)
			taskRepo.CreateOrgTask(ctx, constants.PENDING, constants.MEMBER_BIRTHDAY, orgId)
		} else if currentRewardRuleActivated && !input.IsActive {
			// Cancel org birthday task when de-active birthday reward
			slog.Info("Cancel org birthday task when de-active birthday reward", "org", orgId)
			taskRepo.UpdateOrgTaskStatus(ctx, constants.MEMBER_BIRTHDAY, orgId, constants.PENDING, constants.CANCELLED)
		}

	}

	if err != nil {
		log.Printf("Error updating reward rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	go triggerRewardUpload(orgId, *rewardRule, false)

	render.JSON(w, r, rewardRule)
}

func deleteRewardRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	ruleId := chi.URLParam(r, "ruleId")

	repo := repositories.GetRewardRuleRepository()
	rewardRule, err := repo.GetRewardRuleById(ctx, orgId, ruleId)

	if err != nil {
		log.Printf("Error getting earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	go triggerRewardUpload(orgId, *rewardRule, true)

	rewardRule, err = repo.DeleteRewardRule(ctx, rewardRule)

	if err != nil {
		log.Printf("Error deleting reward rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, rewardRule)
}

func triggerRewardUpload(orgId string, rewardRule models.RewardRule, isDeletion bool) {
	if eb := eventbroker.GetEventBroker(); eb != nil {
		rewardRuleEvent := models.RewardRuleEvent{
			RewardRule:     rewardRule,
			OrganizationId: orgId,
			IsDeleted:      isDeletion,
		}

		dataBytes, err := json.Marshal(rewardRuleEvent)

		if err != nil {
			slog.Error("Error serializing order event:", "error", err)
			return
		}
		rewardPubErr := eb.Publish(context.Background(), eventsLib.Message{
			AggregateId:   fmt.Sprintf("org#%s#reward#%s", orgId, rewardRule.ID),
			AggregateType: workers.GetEventSubjectWithPrefix("Loyalty.rewards"),
			Data:          dataBytes,
		})

		if rewardPubErr != nil {
			slog.Error("Error publishing create reward rule event:", "error", rewardPubErr)
		}
	}
}
