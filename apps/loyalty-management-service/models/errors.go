package models

type ErrorMessageResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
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
