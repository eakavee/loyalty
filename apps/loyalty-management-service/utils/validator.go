package utils

import (
	"encoding/json"
	"net/http"
	"oolio/loyalty-management-service/models"
	"regexp"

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
	validate.RegisterValidation("pageslug", ValidatePageSlug)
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
			var msg string
			if err.Tag() == "pageslug" {
				msg = "PageSlug must be a valid slug (lowercase letters, numbers, and hyphens)"
			} else {
				msg = err.Error()
			}
			valError := GenerateErrorModel(err.Field(), msg)
			result.Errors = append(result.Errors, valError)
		}
		return result
	}
	return nil
}

// ValidatePageSlug implements validator.Func
func ValidatePageSlug(fl validator.FieldLevel) bool {
	pageSlug := fl.Field().String()
	if pageSlug == "" {
		return false // Empty strings are considered invalid
	}

	pageSlugRegex := regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

	return pageSlugRegex.MatchString(pageSlug)
}

// Helper function to validate email
func IsEmail(input string) bool {
	emailRegex := regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	return emailRegex.MatchString(input)
}
