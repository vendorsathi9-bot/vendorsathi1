package response

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Meta struct {
	RequestID  string `json:"request_id"`
	ServedAt   string `json:"served_at"`
	Pagination any    `json:"pagination,omitempty"`
}

type Envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorBody struct {
	Code        string       `json:"code"`
	Message     string       `json:"message"`
	FieldErrors []FieldError `json:"field_errors"`
	Retryable   bool         `json:"retryable"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
	Meta  Meta      `json:"meta"`
}

func RequestID(r *http.Request) string {
	if v := r.Context().Value(ctxRequestIDKey{}); v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	if id := r.Header.Get("X-Request-ID"); id != "" {
		return id
	}
	return ""
}

type ctxRequestIDKey struct{}

func WithRequestID(r *http.Request, id string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), ctxRequestIDKey{}, id))
}

func JSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Data: data,
		Meta: Meta{RequestID: RequestID(r), ServedAt: time.Now().UTC().Format(time.RFC3339)},
	})
}

func JSONPaginated(w http.ResponseWriter, r *http.Request, status int, data any, pagination any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Data: data,
		Meta: Meta{RequestID: RequestID(r), ServedAt: time.Now().UTC().Format(time.RFC3339), Pagination: pagination},
	})
}

func Error(w http.ResponseWriter, r *http.Request, status int, code, message string, fieldErrors []FieldError, retryable bool) {
	if fieldErrors == nil {
		fieldErrors = []FieldError{}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorEnvelope{
		Error: ErrorBody{Code: code, Message: message, FieldErrors: fieldErrors, Retryable: retryable},
		Meta:  Meta{RequestID: RequestID(r), ServedAt: time.Now().UTC().Format(time.RFC3339)},
	})
}
