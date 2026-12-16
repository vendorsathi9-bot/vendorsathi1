package dispatch

import (
	"context"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"net/http"
	"testing"
)

func TestDispatchRejectsMalformedRequestIDBeforeDatabase(t *testing.T) {
	svc := &Service{}
	_, err := svc.Accept(context.Background(), "agent", "invalid")
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusBadRequest {
		t.Fatalf("accept: %v", err)
	}
	err = svc.Decline(context.Background(), "agent", "invalid")
	apiErr, ok = err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusBadRequest {
		t.Fatalf("decline: %v", err)
	}
}
