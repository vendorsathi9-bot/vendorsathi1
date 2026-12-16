package routing

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/provider/groq"
)

type ModelRouter struct {
	mu             sync.RWMutex
	PrimaryModel   string
	fallbackModels []string
	client         *groq.Client
	enabledModels  map[string]bool
	disabledUntil  map[string]time.Time
	cooldown       time.Duration
}

func NewModelRouter(cfg config.Config) *ModelRouter {
	enabled := make(map[string]bool)
	enabled[cfg.PrimaryModel] = true
	for _, m := range cfg.FallbackModels {
		enabled[m] = true
	}
	return &ModelRouter{
		PrimaryModel:   cfg.PrimaryModel,
		fallbackModels: cfg.FallbackModels,
		client:         groq.NewClient(cfg),
		enabledModels:  enabled,
		disabledUntil:  make(map[string]time.Time),
		cooldown:       5 * time.Minute,
	}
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

type ModelRequest struct {
	Model       string
	Messages    []Message
	Tools       []groq.Tool
	ToolChoice  any
	Temperature float64
	MaxTokens   int
}

type ModelResponse struct {
	ModelID      string
	Message      groq.Message
	Usage        groq.Usage
	FinishReason string
}

func (r *ModelRouter) Generate(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	r.mu.RLock()
	primary := r.PrimaryModel
	fallbacks := r.fallbackModels
	enabled := r.enabledModels
	r.mu.RUnlock()

	if !enabled[primary] {
		return nil, errors.New("no eligible models configured")
	}

	models := []string{primary}
	for _, m := range fallbacks {
		if enabled[m] {
			models = append(models, m)
		}
	}

	var lastErr error
	for i, model := range models {
		r.mu.RLock()
		disabledUntil, disabled := r.disabledUntil[model]
		r.mu.RUnlock()
		if disabled && time.Now().Before(disabledUntil) {
			continue
		}

		var groqMessages []groq.Message
		for _, m := range req.Messages {
			var groqToolCalls []groq.ToolCall
			for _, tc := range m.ToolCalls {
				groqToolCalls = append(groqToolCalls, groq.ToolCall{
					ID:       tc.ID,
					Type:     tc.Type,
					Function: groq.Function{Name: tc.Function.Name, Arguments: tc.Function.Arguments},
				})
			}
			groqMessages = append(groqMessages, groq.Message{
				Role:       m.Role,
				Content:    m.Content,
				ToolCalls:  groqToolCalls,
				ToolCallID: m.ToolCallID,
				Name:       m.Name,
			})
		}

		groqReq := groq.ChatCompletionRequest{
			Model:       model,
			Messages:    groqMessages,
			Tools:       req.Tools,
			ToolChoice:  req.ToolChoice,
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
			Stream:      false,
		}

		resp, err := r.client.ChatCompletion(ctx, groqReq)
		if err != nil {
			lastErr = err
			var ge *groq.GroqError
			if errors.As(err, &ge) {
				if ge.IsRateLimit() || ge.IsModelUnavailable() || ge.IsTimeout() {
					r.disableModel(model)
					if i == len(models)-1 {
						return nil, fmt.Errorf("all eligible models exhausted: %w", err)
					}
					continue
				}
				if ge.IsAuthError() {
					r.disableAllModels()
					return nil, fmt.Errorf("authentication error: %w", err)
				}
			}
			return nil, err
		}

		choice := resp.Choices[0]
		return &ModelResponse{
			ModelID:      model,
			Message:      choice.Message,
			Usage:        resp.Usage,
			FinishReason: choice.FinishReason,
		}, nil
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, errors.New("no eligible models available")
}

func (r *ModelRouter) disableModel(model string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.disabledUntil[model] = time.Now().Add(r.cooldown)
}

func (r *ModelRouter) disableAllModels() {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().Add(r.cooldown)
	for m := range r.enabledModels {
		r.disabledUntil[m] = now
	}
}

func (r *ModelRouter) Status() map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()

	status := make(map[string]any)
	now := time.Now()
	for m, enabled := range r.enabledModels {
		disabledUntil, disabled := r.disabledUntil[m]
		ready := enabled && (!disabled || now.After(disabledUntil))
		status[m] = map[string]any{
			"enabled": enabled,
			"ready":   ready,
		}
	}
	status["primary"] = r.PrimaryModel
	status["fallback_available"] = false
	for m, enabled := range r.enabledModels {
		if m != r.PrimaryModel && enabled {
			disabledUntil, disabled := r.disabledUntil[m]
			if !disabled || now.After(disabledUntil) {
				status["fallback_available"] = true
				break
			}
		}
	}
	return status
}
