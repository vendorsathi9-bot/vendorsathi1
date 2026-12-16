package routing

import (
	"context"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
)

func testRouter() *ModelRouter {
	return NewModelRouter(config.Config{
		Enabled:        true,
		Provider:       "groq",
		APIKey:         "test-key",
		PrimaryModel:   "primary-model",
		FallbackModels: []string{"fallback-model"},
		RequestTimeout: time.Second,
	})
}

func TestStatusReportsPrimaryAndFallbackReadiness(t *testing.T) {
	router := testRouter()

	status := router.Status()
	if status["primary"] != "primary-model" {
		t.Fatalf("primary = %v", status["primary"])
	}
	if status["fallback_available"] != true {
		t.Fatalf("fallback_available = %v", status["fallback_available"])
	}
	primary := status["primary-model"].(map[string]any)
	if primary["enabled"] != true || primary["ready"] != true {
		t.Fatalf("primary status = %#v", primary)
	}
	fallback := status["fallback-model"].(map[string]any)
	if fallback["enabled"] != true || fallback["ready"] != true {
		t.Fatalf("fallback status = %#v", fallback)
	}
}

func TestStatusMarksDisabledModelsNotReady(t *testing.T) {
	router := testRouter()
	router.disableModel("primary-model")

	status := router.Status()
	primary := status["primary-model"].(map[string]any)
	if primary["ready"] != false {
		t.Fatalf("primary ready = %v", primary["ready"])
	}
	if status["fallback_available"] != true {
		t.Fatalf("fallback should remain available, got %v", status["fallback_available"])
	}

	router.disableAllModels()
	status = router.Status()
	if status["fallback_available"] != false {
		t.Fatalf("fallback_available = %v", status["fallback_available"])
	}
	for _, model := range []string{"primary-model", "fallback-model"} {
		entry := status[model].(map[string]any)
		if entry["enabled"] != true {
			t.Fatalf("%s should stay configured as enabled", model)
		}
		if entry["ready"] != false {
			t.Fatalf("%s should be not ready during cooldown", model)
		}
	}
}

func TestGenerateFailsClosedWithoutEligibleModels(t *testing.T) {
	router := testRouter()
	router.mu.Lock()
	router.enabledModels["primary-model"] = false
	router.enabledModels["fallback-model"] = false
	router.mu.Unlock()

	_, err := router.Generate(context.Background(), ModelRequest{})
	if err == nil {
		t.Fatal("expected no eligible models error")
	}
}

func TestGenerateReturnsCooldownErrorWhenAllModelsDisabled(t *testing.T) {
	router := testRouter()
	router.disableAllModels()

	_, err := router.Generate(context.Background(), ModelRequest{})
	if err == nil || err.Error() != "no eligible models available" {
		t.Fatalf("expected cooldown error, got %v", err)
	}
}
