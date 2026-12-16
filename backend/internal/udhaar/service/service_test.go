package service

import (
	"context"
	"net/http"
	"testing"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
)

func TestManualRepaymentRejectsUnverifiedUPI(t *testing.T) {
	svc := &Service{}
	_, err := svc.RecordRepayment(context.Background(), "vendor", "customer", "actor", domain.RepaymentRequest{Method: "upi", Amount: domain.NewMoney(100)}, "key", "")
	if err == nil {
		t.Fatal("unverified UPI repayment accepted")
	}
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusConflict {
		t.Fatalf("expected conflict, got %T %v", err, err)
	}
}
