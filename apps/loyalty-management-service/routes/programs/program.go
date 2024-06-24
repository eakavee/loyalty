package programs

import (
	"fmt"
	"log"
	"net/http"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Get("/", getProgram)
	router.Patch("/", updateProgram)
	router.Post("/", createAndEnableProgram)
}

func createAndEnableProgram(w http.ResponseWriter, r *http.Request) {
	var input inputs.CreateProgramInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	repo := repositories.GetProgramRepository()

	program, err := repo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error while getting program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if program != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Program for org already exist",
		})
		return
	}

	program, err = repo.CreateProgram(ctx, orgId, input)

	if err != nil {
		log.Printf("Error creating program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	rewardRuleRepo := repositories.GetRewardRuleRepository()
	earningRuleRepo := repositories.GetEarningRuleRepository()
	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := rewardRuleRepo.CreateRewardRule(ctx, orgId, inputs.CreateRewardRuleInput{
			Name:       "$10.00 Discount Off Entire Sale",
			RewardType: "DISCOUNT_ENTIRE_SALE",
			Payload: map[string]interface{}{
				"discountAmount": map[string]interface{}{
					"type":   "FLAT",
					"amount": 10,
				},
			},
			PointsRequired: 100,
		})
		if err != nil {
			errCh <- err
		}
	}()

	go func() {
		defer wg.Done()
		pointsEarned := int16(1)
		_, err := earningRuleRepo.CreateEarningRule(ctx, orgId, inputs.CreateEarningRuleInput{
			Name:         "Earn 1 point for every $1 spent",
			EarnBy:       "AMOUNT_SPENT",
			PointsEarned: &pointsEarned,
			Payload: map[string]interface{}{
				"amountSpent":             1,
				"includeTaxInAmountSpent": false,
			},
		})
		if err != nil {
			errCh <- err
		}
	}()

	// Close error channel when all goroutines are done
	go func() {
		wg.Wait()
		close(errCh)
	}()

	// Receive errors from error channel
	for err := range errCh {
		log.Printf("Error creating default rules: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, program)
}

func getProgram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	repo := repositories.GetProgramRepository()
	program, err := repo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error  while getting program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if program == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Program for org '%s' not found", orgId),
		})
		return
	}

	render.JSON(w, r, program)
}

func updateProgram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	var input inputs.UpdateProgramInput

	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	repo := repositories.GetProgramRepository()
	program, err := repo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error  while getting program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if program == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Program for org '%s' not found", orgId),
		})
		return
	}

	program, err = repo.UpdateProgram(ctx, program, input)
	if err != nil {
		log.Printf("Error updating program: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, program)
}
