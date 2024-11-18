package models

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/render"
)

type ErrorMessageResponse struct {
	StatusCode int    `json:"-"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	Code       string `json:"code,omitempty"`
}

func (err ErrorMessageResponse) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, err.StatusCode)
	return nil
}

func (err ErrorMessageResponse) String() string {
	out, _ := json.Marshal(err)
	return string(out)
}

type ErrorMessageResponseWithData struct {
	ErrorMessageResponse
	Data any `json:"data,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	ErrorMessageResponse
	Errors []FieldError `json:"errors"`
}
