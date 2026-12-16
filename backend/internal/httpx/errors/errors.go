package errors

import (
	"errors"
	"net/http"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type Code string

const (
	CodeValidation         Code = "VALIDATION_ERROR"
	CodeInvalidID          Code = "INVALID_ID"
	CodeUnauthenticated    Code = "UNAUTHENTICATED"
	CodeForbidden          Code = "FORBIDDEN"
	CodeAccountSuspended   Code = "ACCOUNT_SUSPENDED"
	CodeEmailNotVerified   Code = "EMAIL_NOT_VERIFIED"
	CodeNotFound           Code = "NOT_FOUND"
	CodeRateLimited        Code = "RATE_LIMITED"
	CodeInvalidCredentials Code = "INVALID_CREDENTIALS"
	CodeConflict           Code = "RESOURCE_CONFLICT"
	CodeServiceUnavailable Code = "SERVICE_UNAVAILABLE"
)

type APIError struct {
	Status      int
	Code        Code
	Message     string
	FieldErrors []response.FieldError
	Retryable   bool
	Err         error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code) + ": " + e.Message
}

func (e *APIError) Unwrap() error { return e.Err }

func New(status int, code Code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message, FieldErrors: []response.FieldError{}}
}

func Validation(fieldErrors []response.FieldError) *APIError {
	return &APIError{Status: http.StatusBadRequest, Code: CodeValidation, Message: "Request validation failed.", FieldErrors: fieldErrors}
}

func Write(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		response.Error(w, r, apiErr.Status, string(apiErr.Code), apiErr.Message, apiErr.FieldErrors, apiErr.Retryable)
		return
	}
	response.Error(w, r, http.StatusInternalServerError, string(CodeServiceUnavailable), "Internal server error.", nil, true)
}
