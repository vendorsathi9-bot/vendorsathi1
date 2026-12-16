package groq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

type ChatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Tools       []Tool    `json:"tools,omitempty"`
	ToolChoice  any       `json:"tool_choice,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Tool struct {
	Type     string      `json:"type"`
	Function FunctionDef `json:"function"`
}

type FunctionDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

type ChatCompletionResponse struct {
	ID      string    `json:"id"`
	Object  string    `json:"object"`
	Created int64     `json:"created"`
	Model   string    `json:"model"`
	Choices []Choice  `json:"choices"`
	Usage   Usage     `json:"usage"`
	Error   *APIError `json:"error,omitempty"`
}

type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

func NewClient(cfg config.Config) *Client {
	return &Client{
		apiKey:     cfg.APIKey,
		baseURL:    "https://api.groq.com/openai/v1",
		httpClient: &http.Client{Timeout: cfg.RequestTimeout},
		timeout:    cfg.RequestTimeout,
	}
}

func (c *Client) ChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var result ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		if result.Error != nil {
			return nil, &GroqError{StatusCode: resp.StatusCode, Message: result.Error.Message, Type: result.Error.Type, Code: result.Error.Code}
		}
		return nil, &GroqError{StatusCode: resp.StatusCode, Message: "Groq API error"}
	}

	if len(result.Choices) == 0 {
		return nil, errors.New("empty choices in response")
	}

	return &result, nil
}

type GroqError struct {
	StatusCode int
	Message    string
	Type       string
	Code       string
}

func (e *GroqError) Error() string {
	return fmt.Sprintf("groq error (status=%d, code=%s): %s", e.StatusCode, e.Code, e.Message)
}

func (e *GroqError) IsRateLimit() bool {
	return e.StatusCode == 429 || strings.Contains(strings.ToLower(e.Message), "rate limit") || strings.Contains(strings.ToLower(e.Code), "rate_limit")
}

func (e *GroqError) IsModelUnavailable() bool {
	return e.StatusCode == 503 || e.StatusCode == 404 || strings.Contains(strings.ToLower(e.Message), "model") && (strings.Contains(strings.ToLower(e.Message), "unavailable") || strings.Contains(strings.ToLower(e.Message), "not found"))
}

func (e *GroqError) IsAuthError() bool {
	return e.StatusCode == 401 || e.StatusCode == 403 || strings.Contains(strings.ToLower(e.Code), "auth")
}

func (e *GroqError) IsTimeout() bool {
	return e.StatusCode == 504 || strings.Contains(strings.ToLower(e.Message), "timeout")
}
