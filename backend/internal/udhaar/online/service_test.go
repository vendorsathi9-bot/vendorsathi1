package online

import (
	"context"
	"net/http"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

func TestCreateFailsClosedWithoutTestKeys(t *testing.T) {
	svc := &Service{Config: &config.Config{RazorpayMode: "test"}}
	_, err := svc.Create(context.Background(), "customer", "account", 100)
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusServiceUnavailable {
		t.Fatalf("expected unavailable, got %v", err)
	}
}
func TestWebhookRequiresValidSignature(t *testing.T) {
	svc := &Service{Config: &config.Config{RazorpayWebhookSecret: "secret"}}
	_, err := svc.Webhook(context.Background(), []byte(`{"event":"payment.captured"}`), "bad")
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusBadRequest {
		t.Fatalf("expected rejected signature, got %v", err)
	}
}
