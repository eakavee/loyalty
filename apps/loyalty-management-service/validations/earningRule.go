package validations

import (
	"context"
	"log"
	"net/http"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"slices"
)

func hasOverlappingLocations(locations1, locations2 []string) bool {
	for _, loc1 := range locations1 {
		for _, loc2 := range locations2 {
			if loc1 == loc2 {
				return true // Found overlapping location
			}
		}
	}
	return false // No overlapping locations found
}

func EarningRulePayload(w http.ResponseWriter, ctx context.Context, orgId string, earningRule *models.EarningRule) (*models.ValidationErrorResponse, error) {
	result := &models.ValidationErrorResponse{
		ErrorMessageResponse: models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Validation Error",
		},
		Errors: []models.FieldError{},
	}
	repo := repositories.GetEarningRuleRepository()
	allRules, err := repo.GetAllEarningRulesOfSameType(ctx, orgId, earningRule.EarnBy)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return nil, err
	}
	inputUntypedPayload, payloadValErr, err := utils.TransformPayload(earningRule.EarnBy, earningRule.Payload)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error processing payload", err)
		return nil, err
	}
	if payloadValErr != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Println("Error processing payload", payloadValErr)
		return payloadValErr, nil
	}
	for _, rule := range allRules {
		untypedPayload, payloadValErr, err := utils.TransformPayload(rule.EarnBy, rule.Payload)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			log.Println("Invalid Payload", payloadValErr)
			continue
		}
		switch earningRule.EarnBy {
		case constants.AMOUNT_SPENT:
			if rule.ID != earningRule.ID && rule.EarnBy == constants.AMOUNT_SPENT && hasOverlappingLocations(rule.Locations, earningRule.Locations) {
				valError := utils.GenerateErrorModel("Locations", "rule of type AMOUNT_SPENT already exist")
				result.Errors = append(result.Errors, valError)
				return result, nil
			}
		case constants.PRODUCT_PURCHASE:
			payload := untypedPayload.(inputs.ApplicableItem)
			productsSlice := make([]string, 0)
			for _, product := range payload.ApplicableItems {
				productsSlice = append(productsSlice, product.RefId)
			}
			payload = inputUntypedPayload.(inputs.ApplicableItem)
			for _, product := range payload.ApplicableItems {
				if rule.ID != earningRule.ID && slices.Contains(productsSlice, product.RefId) && hasOverlappingLocations(rule.Locations, earningRule.Locations) {
					valError := utils.GenerateErrorModel("Locations", "rule for product already exist")
					result.Errors = append(result.Errors, valError)
					return result, nil
				}
			}
		case constants.CATEGORY_PURCHASE:
			payload := untypedPayload.(inputs.ApplicableItem)
			categorySlice := make([]string, 0)
			for _, category := range payload.ApplicableItems {
				categorySlice = append(categorySlice, category.RefId)
			}
			payload = inputUntypedPayload.(inputs.ApplicableItem)
			for _, category := range payload.ApplicableItems {
				if rule.ID != earningRule.ID && slices.Contains(categorySlice, category.RefId) && hasOverlappingLocations(rule.Locations, earningRule.Locations) {
					valError := utils.GenerateErrorModel("Locations", "rule for category already exist")
					result.Errors = append(result.Errors, valError)
					return result, nil
				}
			}
		}
	}

	return nil, nil
}
