package groq

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Client{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
		timeout:    time.Second,
	}
}

func TestChatCompletionSendsAuthAndParsesResponse(t *testing.T) {
	var gotAuth string
	var gotBody ChatCompletionRequest
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content type = %q", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request: %v", err)
		}
		_ = json.NewEncoder(w).Encode(ChatCompletionResponse{
			ID: "chat-1",
			Choices: []Choice{{
				Message:      Message{Role: "assistant", Content: "hello"},
				FinishReason: "stop",
			}},
			Usage: Usage{TotalTokens: 3},
		})
	})

	response, err := client.ChatCompletion(context.Background(), ChatCompletionRequest{
		Model:    "primary-model",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if gotBody.Model != "primary-model" || gotBody.Messages[0].Content != "hi" {
		t.Fatalf("request body = %+v", gotBody)
	}
	if response.Choices[0].Message.Content != "hello" || response.Usage.TotalTokens != 3 {
		t.Fatalf("response = %+v", response)
	}
}

func TestChatCompletionReturnsTypedErrorsForFailClosedRouting(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		rateLimit   bool
		unavailable bool
		auth        bool
		timeout     bool
	}{
		{
			name:      "rate limit",
			status:    http.StatusTooManyRequests,
			body:      `{"error":{"message":"rate limit reached","code":"rate_limit_exceeded"}}`,
			rateLimit: true,
		},
		{
			name:        "model unavailable",
			status:      http.StatusNotFound,
			body:        `{"error":{"message":"model not found","code":"model_not_found"}}`,
			unavailable: true,
		},
		{
			name:   "auth",
			status: http.StatusUnauthorized,
			body:   `{"error":{"message":"invalid key"}}`,
			auth:   true,
		},
		{
			name:    "timeout",
			status:  http.StatusGatewayTimeout,
			body:    `{"error":{"message":"upstream timeout"}}`,
			timeout: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			})

			_, err := client.ChatCompletion(context.Background(), ChatCompletionRequest{Model: "m"})
			if err == nil {
				t.Fatal("expected an error")
			}
			ge, ok := err.(*GroqError)
			if !ok {
				t.Fatalf("expected *GroqError, got %T", err)
			}
			if ge.IsRateLimit() != test.rateLimit {
				t.Fatalf("rate limit = %v", ge.IsRateLimit())
			}
			if ge.IsModelUnavailable() != test.unavailable {
				t.Fatalf("unavailable = %v", ge.IsModelUnavailable())
			}
			if ge.IsAuthError() != test.auth {
				t.Fatalf("auth = %v", ge.IsAuthError())
			}
			if ge.IsTimeout() != test.timeout {
				t.Fatalf("timeout = %v", ge.IsTimeout())
			}
		})
	}
}

func TestChatCompletionRejectsMalformedAndEmptyResponses(t *testing.T) {
	t.Run("malformed json", func(t *testing.T) {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("not-json"))
		})
		if _, err := client.ChatCompletion(context.Background(), ChatCompletionRequest{}); err == nil ||
			!strings.Contains(err.Error(), "decode response") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})

	t.Run("empty choices", func(t *testing.T) {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(ChatCompletionResponse{ID: "chat-1"})
		})
		if _, err := client.ChatCompletion(context.Background(), ChatCompletionRequest{}); err == nil ||
			!strings.Contains(err.Error(), "empty choices") {
			t.Fatalf("expected empty choices error, got %v", err)
		}
	})
}
