package agentops

import (
	"context"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"net/http"
	"testing"
)

func TestAvailabilityRejectsInvalidStatusBeforeDatabase(t *testing.T) {
	_, err := (&Service{}).SetAvailability(context.Background(), "agent", "online", "")
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != http.StatusBadRequest {
		t.Fatalf("expected 400 validation error, got %v", err)
	}
}
func TestCapacityRejectsOutOfRangeBeforeDatabase(t *testing.T) {
	for _, cap := range []int{0, -1, 21} {
		_, err := (&Service{}).SetCapacity(context.Background(), "admin", cap, "")
		apiErr, ok := err.(*httpxerrors.APIError)
		if !ok || apiErr.Status != http.StatusBadRequest {
			t.Fatalf("cap %d: expected 400, got %v", cap, err)
		}
	}
}
