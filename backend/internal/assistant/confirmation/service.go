package confirmation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
)

var (
	ErrPendingActionNotFound         = errors.New("pending action not found")
	ErrPendingActionForbidden        = errors.New("pending action access forbidden")
	ErrPendingActionExpired          = errors.New("pending action expired")
	ErrPendingActionAlreadyProcessed = errors.New("pending action already processed")
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) Create(ctx context.Context, p *model.PendingAction) error {
	const q = `
		INSERT INTO assistant_pending_actions (id, session_id, user_id, tool_name, validated_arguments, human_summary, status, idempotency_key, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
	`
	_, err := r.DB.ExecContext(ctx, q,
		p.ID, p.SessionID, p.UserID, p.ToolName, p.ValidatedArguments,
		p.HumanSummary, p.Status, p.IdempotencyKey, p.ExpiresAt,
	)
	return err
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*model.PendingAction, error) {
	const q = `
		SELECT id, session_id, user_id, tool_name, validated_arguments, human_summary, status, idempotency_key, expires_at, confirmed_at, completed_at, created_at
		FROM assistant_pending_actions WHERE id = $1
	`
	var p model.PendingAction
	var confirmedAt, completedAt sql.NullTime
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&p.ID, &p.SessionID, &p.UserID, &p.ToolName, &p.ValidatedArguments,
		&p.HumanSummary, &p.Status, &p.IdempotencyKey, &p.ExpiresAt,
		&confirmedAt, &completedAt, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPendingActionNotFound
	}
	if err != nil {
		return nil, err
	}
	if confirmedAt.Valid {
		p.ConfirmedAt = &confirmedAt.Time
	}
	if completedAt.Valid {
		p.CompletedAt = &completedAt.Time
	}
	return &p, nil
}

func (r *PostgresRepository) GetBySession(ctx context.Context, sessionID string) ([]model.PendingAction, error) {
	const q = `
		SELECT id, session_id, user_id, tool_name, validated_arguments, human_summary, status, idempotency_key, expires_at, confirmed_at, completed_at, created_at
		FROM assistant_pending_actions WHERE session_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.DB.QueryContext(ctx, q, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var actions []model.PendingAction
	for rows.Next() {
		var p model.PendingAction
		var confirmedAt, completedAt sql.NullTime
		if err := rows.Scan(&p.ID, &p.SessionID, &p.UserID, &p.ToolName, &p.ValidatedArguments, &p.HumanSummary, &p.Status, &p.IdempotencyKey, &p.ExpiresAt, &confirmedAt, &completedAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		if confirmedAt.Valid {
			p.ConfirmedAt = &confirmedAt.Time
		}
		if completedAt.Valid {
			p.CompletedAt = &completedAt.Time
		}
		actions = append(actions, p)
	}
	return actions, rows.Err()
}

func (r *PostgresRepository) Update(ctx context.Context, p *model.PendingAction) error {
	const q = `
		UPDATE assistant_pending_actions
		SET status = $2, confirmed_at = $3, completed_at = $4
		WHERE id = $1
	`
	res, err := r.DB.ExecContext(ctx, q, p.ID, p.Status, p.ConfirmedAt, p.CompletedAt)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrPendingActionNotFound
	}
	return nil
}

func (r *PostgresRepository) MarkExpired(ctx context.Context, before time.Time) (int, error) {
	const q = `UPDATE assistant_pending_actions SET status = 'expired' WHERE status = 'pending' AND expires_at < $1`
	res, err := r.DB.ExecContext(ctx, q, before)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

type Service struct {
	Repo  model.PendingActionRepository
	Audit AuditLogger
}

type AuditLogger interface {
	Log(ctx context.Context, actorUserID *string, actorType, action, entityType string, entityID *string, before, after any, reason, requestID string) error
}

func NewService(repo model.PendingActionRepository, audit AuditLogger) *Service {
	return &Service{Repo: repo, Audit: audit}
}

func (s *Service) CreatePendingAction(ctx context.Context, userID, sessionID, toolName string, validatedArgs json.RawMessage, humanSummary, idempotencyKey string, ttl time.Duration, requestID string) (*model.PendingAction, error) {
	action := &model.PendingAction{
		ID:                 newActionID(),
		SessionID:          sessionID,
		UserID:             userID,
		ToolName:           toolName,
		ValidatedArguments: string(validatedArgs),
		HumanSummary:       humanSummary,
		Status:             model.PendingActionPending,
		IdempotencyKey:     idempotencyKey,
		ExpiresAt:          time.Now().Add(ttl),
	}
	if err := s.Repo.Create(ctx, action); err != nil {
		return nil, err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "pending_action.create", "assistant_pending_action", &action.ID, nil,
		map[string]any{"tool": toolName, "summary": humanSummary, "ttl_minutes": ttl.Minutes()}, "", requestID)
	return action, nil
}

func (s *Service) GetPendingAction(ctx context.Context, userID, actionID, requestID string) (*model.PendingAction, error) {
	action, err := s.Repo.GetByID(ctx, actionID)
	if err != nil {
		return nil, err
	}
	if action.UserID != userID {
		return nil, ErrPendingActionForbidden
	}
	return action, nil
}

func (s *Service) ConfirmAction(ctx context.Context, userID, actionID, requestID string) (*model.PendingAction, error) {
	action, err := s.Repo.GetByID(ctx, actionID)
	if err != nil {
		return nil, err
	}
	if action.UserID != userID {
		return nil, ErrPendingActionForbidden
	}
	if action.Status != model.PendingActionPending {
		if action.Status == model.PendingActionExecuted {
			return nil, ErrPendingActionAlreadyProcessed
		}
		return nil, fmt.Errorf("action cannot be confirmed: status=%s", action.Status)
	}
	if time.Now().After(action.ExpiresAt) {
		action.Status = model.PendingActionExpired
		_ = s.Repo.Update(ctx, action)
		return nil, ErrPendingActionExpired
	}

	now := time.Now()
	action.Status = model.PendingActionConfirmed
	action.ConfirmedAt = &now
	if err := s.Repo.Update(ctx, action); err != nil {
		return nil, err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "pending_action.confirm", "assistant_pending_action", &actionID, nil, nil, "", requestID)
	return action, nil
}

func (s *Service) RejectAction(ctx context.Context, userID, actionID, requestID string) (*model.PendingAction, error) {
	action, err := s.Repo.GetByID(ctx, actionID)
	if err != nil {
		return nil, err
	}
	if action.UserID != userID {
		return nil, ErrPendingActionForbidden
	}
	if action.Status != model.PendingActionPending {
		return nil, fmt.Errorf("action cannot be rejected: status=%s", action.Status)
	}

	now := time.Now()
	action.Status = model.PendingActionRejected
	action.CompletedAt = &now
	if err := s.Repo.Update(ctx, action); err != nil {
		return nil, err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "pending_action.reject", "assistant_pending_action", &actionID, nil, nil, "", requestID)
	return action, nil
}

func (s *Service) MarkExecuted(ctx context.Context, actionID string) error {
	action, err := s.Repo.GetByID(ctx, actionID)
	if err != nil {
		return err
	}
	now := time.Now()
	action.Status = model.PendingActionExecuted
	action.CompletedAt = &now
	if err := s.Repo.Update(ctx, action); err != nil {
		return err
	}
	return nil
}

func (s *Service) MarkFailed(ctx context.Context, actionID string) error {
	action, err := s.Repo.GetByID(ctx, actionID)
	if err != nil {
		return err
	}
	now := time.Now()
	action.Status = model.PendingActionFailed
	action.CompletedAt = &now
	if err := s.Repo.Update(ctx, action); err != nil {
		return err
	}
	return nil
}

func (s *Service) CleanupExpired(ctx context.Context) (int, error) {
	return s.Repo.MarkExpired(ctx, time.Now())
}

func newActionID() string {
	return fmt.Sprintf("pa_%d", time.Now().UnixNano())
}
