package message

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
)

var (
	ErrMessageNotFound = errors.New("message not found")
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) Create(ctx context.Context, m *model.Message) error {
	const q = `
		INSERT INTO assistant_messages (id, session_id, user_id, message_role, input_type, content, language, tool_name, tool_call_id, tool_arguments, tool_result, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
	`
	_, err := r.DB.ExecContext(ctx, q,
		m.ID, m.SessionID, m.UserID, m.MessageRole, m.InputType,
		m.Content, m.Language, m.ToolName, m.ToolCallID, m.ToolArguments, m.ToolResult,
	)
	return err
}

func (r *PostgresRepository) GetBySession(ctx context.Context, sessionID string, limit int, beforeID string) ([]model.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var q string
	var args []any
	if beforeID != "" {
		q = `
			SELECT id, session_id, user_id, message_role, input_type, content, language, tool_name, tool_call_id, COALESCE(tool_arguments,''), COALESCE(tool_result,''), created_at
			FROM assistant_messages WHERE session_id = $1 AND id < $2
			ORDER BY created_at DESC LIMIT $3
		`
		args = []any{sessionID, beforeID, limit}
	} else {
		q = `
			SELECT id, session_id, user_id, message_role, input_type, content, language, tool_name, tool_call_id, COALESCE(tool_arguments,''), COALESCE(tool_result,''), created_at
			FROM assistant_messages WHERE session_id = $1
			ORDER BY created_at DESC LIMIT $2
		`
		args = []any{sessionID, limit}
	}
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.Message
	for rows.Next() {
		var m model.Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.UserID, &m.MessageRole, &m.InputType, &m.Content, &m.Language, &m.ToolName, &m.ToolCallID, &m.ToolArguments, &m.ToolResult, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*model.Message, error) {
	const q = `
		SELECT id, session_id, user_id, message_role, input_type, content, language, tool_name, tool_call_id, COALESCE(tool_arguments,''), COALESCE(tool_result,''), created_at
		FROM assistant_messages WHERE id = $1
	`
	var m model.Message
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&m.ID, &m.SessionID, &m.UserID, &m.MessageRole, &m.InputType,
		&m.Content, &m.Language, &m.ToolName, &m.ToolCallID, &m.ToolArguments, &m.ToolResult, &m.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMessageNotFound
	}
	return &m, err
}

type MessageService struct {
	Repo  *PostgresRepository
	Audit AuditLogger
}

type AuditLogger interface {
	Log(ctx context.Context, actorUserID *string, actorType, action, entityType string, entityID *string, before, after any, reason, requestID string) error
}

func NewMessageService(repo *PostgresRepository, audit AuditLogger) *MessageService {
	return &MessageService{Repo: repo, Audit: audit}
}

func (s *MessageService) CreateMessage(ctx context.Context, m *model.Message, requestID string) error {
	if err := s.Repo.Create(ctx, m); err != nil {
		return err
	}
	_ = s.Audit.Log(ctx, &m.UserID, "assistant", "message.create", "assistant_message", &m.ID, nil,
		map[string]any{"session_id": m.SessionID, "role": m.MessageRole, "type": m.InputType}, "", requestID)
	return nil
}

func (s *MessageService) GetHistory(ctx context.Context, sessionID, userID string, limit int, beforeID string) ([]model.Message, error) {
	msgs, err := s.Repo.GetBySession(ctx, sessionID, limit, beforeID)
	if err != nil {
		return nil, err
	}
	for _, m := range msgs {
		if m.UserID != userID {
			return nil, ErrMessageNotFound
		}
	}
	return msgs, nil
}

func (s *MessageService) GetMessage(ctx context.Context, id string) (*model.Message, error) {
	return s.Repo.GetByID(ctx, id)
}

func (s *MessageService) CreateUserMessage(ctx context.Context, sessionID, userID, text, inputType, languageHint, requestID string) (*model.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("empty message")
	}
	m := &model.Message{
		ID:          newMessageID(),
		SessionID:   sessionID,
		UserID:      userID,
		MessageRole: "user",
		InputType:   inputType,
		Content:     text,
		Language:    languageHint,
	}
	if err := s.Repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MessageService) CreateAssistantMessage(ctx context.Context, sessionID, userID, text, language, requestID string) (*model.Message, error) {
	m := &model.Message{
		ID:          newMessageID(),
		SessionID:   sessionID,
		UserID:      userID,
		MessageRole: "assistant",
		InputType:   "text",
		Content:     text,
		Language:    language,
	}
	if err := s.Repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MessageService) CreateToolMessage(ctx context.Context, sessionID, userID, toolName, toolCallID, result string, requestID string) (*model.Message, error) {
	m := &model.Message{
		ID:          newMessageID(),
		SessionID:   sessionID,
		UserID:      userID,
		MessageRole: "tool",
		InputType:   "tool",
		ToolName:    toolName,
		ToolCallID:  toolCallID,
		ToolResult:  result,
	}
	if err := s.Repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func newMessageID() string {
	return fmt.Sprintf("am_%d_%s", time.Now().UnixNano(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = "0123456789abcdef"[time.Now().UnixNano()%16]
	}
	return string(b)
}
