package model

import (
	"context"
	"time"
)

type Session struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	RoleSnapshot   string     `json:"role_snapshot"`
	LanguageHint   string     `json:"language_hint,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	LastActivityAt time.Time  `json:"last_activity_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type SessionStatus string

const (
	SessionActive   SessionStatus = "active"
	SessionClosed   SessionStatus = "closed"
	SessionExpired  SessionStatus = "expired"
	SessionArchived SessionStatus = "archived"
)

type Message struct {
	ID            string    `json:"id"`
	SessionID     string    `json:"session_id"`
	UserID        string    `json:"user_id"`
	MessageRole   string    `json:"message_role"` // user, assistant, tool, system
	InputType     string    `json:"input_type"`   // speech, text, system, tool
	Content       string    `json:"content"`
	Language      string    `json:"language,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	ToolName      string    `json:"tool_name,omitempty"`
	ToolCallID    string    `json:"tool_call_id,omitempty"`
	ToolArguments string    `json:"tool_arguments,omitempty"`
	ToolResult    string    `json:"tool_result,omitempty"`
}

type Summary struct {
	ID                  string    `json:"id"`
	SessionID           string    `json:"session_id"`
	SummaryText         string    `json:"summary_text"`
	CoveredThroughMsgID string    `json:"covered_through_message_id"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ToolLog struct {
	ID              string     `json:"id"`
	SessionID       string     `json:"session_id"`
	MessageID       string     `json:"message_id"`
	UserID          string     `json:"user_id"`
	ToolName        string     `json:"tool_name"`
	ArgumentDigest  string     `json:"argument_digest,omitempty"`
	ExecutionStatus string     `json:"execution_status"`
	IdempotencyKey  string     `json:"idempotency_key,omitempty"`
	StartedAt       time.Time  `json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	ErrorCode       string     `json:"error_code,omitempty"`
}

type PendingAction struct {
	ID                 string     `json:"id"`
	SessionID          string     `json:"session_id"`
	UserID             string     `json:"user_id"`
	ToolName           string     `json:"tool_name"`
	ValidatedArguments string     `json:"validated_arguments"`
	HumanSummary       string     `json:"human_summary"`
	Status             string     `json:"status"` // pending, confirmed, rejected, expired, executed, failed
	IdempotencyKey     string     `json:"idempotency_key"`
	ExpiresAt          time.Time  `json:"expires_at"`
	ConfirmedAt        *time.Time `json:"confirmed_at,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

const (
	PendingActionPending   = "pending"
	PendingActionConfirmed = "confirmed"
	PendingActionRejected  = "rejected"
	PendingActionExpired   = "expired"
	PendingActionExecuted  = "executed"
	PendingActionFailed    = "failed"
)

type SessionRepository interface {
	Create(ctx context.Context, s *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	GetByUser(ctx context.Context, userID string, limit int) ([]Session, error)
	Update(ctx context.Context, s *Session) error
	MarkDeleted(ctx context.Context, id string) error
}

type MessageRepository interface {
	Create(ctx context.Context, m *Message) error
	GetBySession(ctx context.Context, sessionID string, limit int, beforeID string) ([]Message, error)
	GetByID(ctx context.Context, id string) (*Message, error)
}

type SummaryRepository interface {
	Create(ctx context.Context, s *Summary) error
	GetBySession(ctx context.Context, sessionID string) (*Summary, error)
	Update(ctx context.Context, s *Summary) error
}

type ToolLogRepository interface {
	Create(ctx context.Context, t *ToolLog) error
	GetBySession(ctx context.Context, sessionID string, limit int) ([]ToolLog, error)
}

type PendingActionRepository interface {
	Create(ctx context.Context, p *PendingAction) error
	GetByID(ctx context.Context, id string) (*PendingAction, error)
	GetBySession(ctx context.Context, sessionID string) ([]PendingAction, error)
	Update(ctx context.Context, p *PendingAction) error
	MarkExpired(ctx context.Context, before time.Time) (int, error)
}

type ProviderStatus struct {
	AssistantAvailable bool          `json:"assistant_available"`
	Provider           string        `json:"provider"`
	ModelStatus        []ModelStatus `json:"model_status"`
	FallbackAvailable  bool          `json:"fallback_available"`
	Message            string        `json:"message,omitempty"`
}

type ModelStatus struct {
	Model   string `json:"model"`
	Enabled bool   `json:"enabled"`
	Ready   bool   `json:"ready"`
}
