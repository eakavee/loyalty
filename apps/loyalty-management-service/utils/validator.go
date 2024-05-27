package utils

import (
	"encoding/json"
	"net/http"
	"oolio/loyalty-management-service/models"

	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func GenerateErrorModel(field string, err string) models.FieldError {
	valError := models.FieldError{
		Field:   field,
		Message: err,
	}
	return valError
}

func init() {
	validate = validator.New(validator.WithRequiredStructEnabled())
}

func ValidateRequestBody(request *http.Request, out any) *models.ValidationErrorResponse {
	json.NewDecoder(request.Body).Decode(out)
	err := ValidateInput(out)
	if err != nil {
		render.Status(request, http.StatusBadRequest)
		return err
	}
	return nil
}

func ValidateInput(out any) *models.ValidationErrorResponse {
	err := validate.Struct(out)
	if err != nil {
		result := &models.ValidationErrorResponse{
			ErrorMessageResponse: models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusBadRequest),
				Message: "Validation Error",
			},
			Errors: []models.FieldError{},
		}
		for _, err := range err.(validator.ValidationErrors) {
			valError := GenerateErrorModel(err.Field(), err.Error())
			result.Errors = append(result.Errors, valError)
		}
		return result
	}
	return nil
}
