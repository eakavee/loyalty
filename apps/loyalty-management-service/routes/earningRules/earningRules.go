package earningrules

import (
	"log"
	"net/http"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"oolio/loyalty-management-service/validations"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Get("/", getEarningRules)
	router.Post("/", createEarningRules)
	router.Patch("/{ruleId}", updateEarningRules)
	router.Delete("/{ruleId}", deleteEarningRules)
}

func getEarningRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	cursor := r.URL.Query().Get("cursor")
	limit := int32(20)
	locationId := r.URL.Query().Get("locationId")

	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}
	repo := repositories.GetEarningRuleRepository()

	earningRules, err := repo.GetEarningRules(ctx, orgId, cursor, limit, locationId)
	if err != nil {
		log.Printf("Error getting earning rules: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, earningRules)
}

func createEarningRules(w http.ResponseWriter, r *http.Request) {
	var input inputs.CreateEarningRuleInput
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
	repo := repositories.GetEarningRuleRepository()
	payload, payloadValErr, err := utils.TransformPayload(input.EarnBy, input.Payload)
	if err != nil {
		log.Printf("Error while transforming payload: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if payloadValErr != nil {
		log.Printf("Invalid Payload: %s", err)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, payloadValErr)
		return
	}

	inputModel := models.EarningRule{
		Name:         input.Name,
		EarnBy:       input.EarnBy,
		PointsEarned: input.PointsEarned,
		Locations:    input.Locations,
		Payload:      input.Payload,
	}
	error, err := validations.EarningRulePayload(w, ctx, orgId, &inputModel)
	if err != nil {
		log.Printf("Error validating earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if error != nil {
		log.Printf("Error validating earning rule: %s", error)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, error)
		return
	}
	input.Payload = payload
	earningRule, err := repo.CreateEarningRule(ctx, orgId, input)

	if err != nil {
		log.Printf("Error creating earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, earningRule)
}

func updateEarningRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	ruleId := chi.URLParam(r, "ruleId")
	var input inputs.UpdateEarningRuleInput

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

	repo := repositories.GetEarningRuleRepository()
	earningRule, err := repo.GetEarningRuleById(ctx, orgId, ruleId)

	if err != nil {
		log.Printf("Error getting earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if earningRule == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid earning rule ID",
		})
		return
	}
	payload, payloadValErr, err := utils.TransformPayload(input.EarnBy, input.Payload)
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
	inputModel := models.EarningRule{
		ID:           ruleId,
		Name:         input.Name,
		EarnBy:       input.EarnBy,
		PointsEarned: input.PointsEarned,
		Locations:    input.Locations,
		Payload:      input.Payload,
	}
	error, err := validations.EarningRulePayload(w, ctx, orgId, &inputModel)
	if err != nil {
		log.Printf("Error validating earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if error != nil {
		log.Printf("Error validating earning rule: %s", error)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, error)
		return
	}
	input.Payload = payload
	earningRule, err = repo.UpdateEarningRule(ctx, earningRule, input)

	if err != nil {
		log.Printf("Error updating earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, earningRule)
}

func deleteEarningRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	ruleId := chi.URLParam(r, "ruleId")

	repo := repositories.GetEarningRuleRepository()
	earningRule, err := repo.GetEarningRuleById(ctx, orgId, ruleId)

	if err != nil {
		log.Printf("Error getting earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	earningRule, err = repo.DeleteEarningRule(ctx, earningRule)

	if err != nil {
		log.Printf("Error deleting earning rule: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, earningRule)
}
