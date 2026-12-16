package routing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDistanceMetresUsesOSRMRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/route/v1/driving/77.100000,12.100000;77.200000,12.200000") {
			t.Errorf("unexpected route path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"Ok","routes":[{"distance":1234.6}]}`))
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, Profile: "driving", HTTPClient: server.Client(), MaxRetries: 1}
	metres, err := client.DistanceMetres(context.Background(), 12.1, 77.1, 12.2, 77.2)
	if err != nil || metres != 1235 {
		t.Fatalf("distance=%d, err=%v", metres, err)
	}
}

func TestDistanceMetresRetriesWithoutFabricatingDistance(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		_, _ = w.Write([]byte(`{"code":"NoRoute","routes":[]}`))
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, Profile: "driving", HTTPClient: server.Client(), MaxRetries: 1}
	if _, err := client.DistanceMetres(context.Background(), 12.1, 77.1, 12.2, 77.2); err != ErrUnavailable {
		t.Fatalf("expected unavailable route, got %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected two attempts, got %d", attempts)
	}
}
