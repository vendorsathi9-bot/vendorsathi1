package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
)

var (
	ErrSessionNotFound  = errors.New("session not found")
	ErrSessionForbidden = errors.New("session access forbidden")
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) Create(ctx context.Context, s *model.Session) error {
	const q = `
		INSERT INTO assistant_sessions (id, user_id, role_snapshot, language_hint, status, created_at, updated_at, last_activity_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW(), NOW())
	`
	_, err := r.DB.ExecContext(ctx, q, s.ID, s.UserID, s.RoleSnapshot, s.LanguageHint, s.Status)
	return err
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*model.Session, error) {
	const q = `
		SELECT id, user_id, role_snapshot, language_hint, status, created_at, updated_at, last_activity_at, deleted_at
		FROM assistant_sessions WHERE id = $1
	`
	var s model.Session
	var deletedAt sql.NullTime
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&s.ID, &s.UserID, &s.RoleSnapshot, &s.LanguageHint, &s.Status,
		&s.CreatedAt, &s.UpdatedAt, &s.LastActivityAt, &deletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	if deletedAt.Valid {
		s.DeletedAt = &deletedAt.Time
	}
	return &s, nil
}

func (r *PostgresRepository) GetByUser(ctx context.Context, userID string, limit int) ([]model.Session, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	const q = `
		SELECT id, user_id, role_snapshot, language_hint, status, created_at, updated_at, last_activity_at, deleted_at
		FROM assistant_sessions WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY last_activity_at DESC LIMIT $2
	`
	rows, err := r.DB.QueryContext(ctx, q, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []model.Session
	for rows.Next() {
		var s model.Session
		var deletedAt sql.NullTime
		if err := rows.Scan(&s.ID, &s.UserID, &s.RoleSnapshot, &s.LanguageHint, &s.Status, &s.CreatedAt, &s.UpdatedAt, &s.LastActivityAt, &deletedAt); err != nil {
			return nil, err
		}
		if deletedAt.Valid {
			s.DeletedAt = &deletedAt.Time
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *PostgresRepository) Update(ctx context.Context, s *model.Session) error {
	const q = `
		UPDATE assistant_sessions
		SET status = $2, language_hint = $3, updated_at = NOW(), last_activity_at = NOW()
		WHERE id = $1
	`
	res, err := r.DB.ExecContext(ctx, q, s.ID, s.Status, s.LanguageHint)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrSessionNotFound
	}
	return nil
}

func (r *PostgresRepository) MarkDeleted(ctx context.Context, id string) error {
	const q = `UPDATE assistant_sessions SET deleted_at = NOW(), status = 'archived' WHERE id = $1`
	res, err := r.DB.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrSessionNotFound
	}
	return nil
}

type SessionService struct {
	Repo  *PostgresRepository
	Audit AuditLogger
}

type AuditLogger interface {
	Log(ctx context.Context, actorUserID *string, actorType, action, entityType string, entityID *string, before, after any, reason, requestID string) error
}

func NewSessionService(repo *PostgresRepository, audit AuditLogger) *SessionService {
	return &SessionService{Repo: repo, Audit: audit}
}

func (s *SessionService) CreateSession(ctx context.Context, userID, roleSnapshot, languageHint, requestID string) (*model.Session, error) {
	if languageHint == "" {
		languageHint = "en"
	}
	session := &model.Session{
		ID:           newSessionID(),
		UserID:       userID,
		RoleSnapshot: roleSnapshot,
		LanguageHint: languageHint,
		Status:       string(model.SessionActive),
	}
	if err := s.Repo.Create(ctx, session); err != nil {
		return nil, err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "session.create", "assistant_session", &session.ID, nil,
		map[string]any{"language_hint": languageHint, "role": roleSnapshot}, "", requestID)
	return session, nil
}

func (s *SessionService) GetSession(ctx context.Context, userID, sessionID, requestID string) (*model.Session, error) {
	session, err := s.Repo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.UserID != userID {
		_ = s.Audit.Log(ctx, &userID, "assistant", "session.forbidden", "assistant_session", &sessionID, nil, nil, "", requestID)
		return nil, ErrSessionForbidden
	}
	if session.DeletedAt != nil {
		return nil, ErrSessionNotFound
	}
	return session, nil
}

func (s *SessionService) ListSessions(ctx context.Context, userID string, limit int) ([]model.Session, error) {
	return s.Repo.GetByUser(ctx, userID, limit)
}

func (s *SessionService) UpdateActivity(ctx context.Context, sessionID string) error {
	const q = `UPDATE assistant_sessions SET last_activity_at = NOW() WHERE id = $1`
	_, err := s.Repo.DB.ExecContext(ctx, q, sessionID)
	return err
}

func (s *SessionService) CloseSession(ctx context.Context, userID, sessionID, requestID string) error {
	session, err := s.Repo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.UserID != userID {
		return ErrSessionForbidden
	}
	session.Status = string(model.SessionClosed)
	if err := s.Repo.Update(ctx, session); err != nil {
		return err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "session.close", "assistant_session", &sessionID, nil, nil, "", requestID)
	return nil
}

func (s *SessionService) DeleteSession(ctx context.Context, userID, sessionID, requestID string) error {
	err := s.Repo.MarkDeleted(ctx, sessionID)
	if errors.Is(err, ErrSessionNotFound) {
		return err
	}
	if err != nil {
		return err
	}
	_ = s.Audit.Log(ctx, &userID, "assistant", "session.delete", "assistant_session", &sessionID, nil, nil, "", requestID)
	return nil
}

func newSessionID() string {
	return fmt.Sprintf("as_%d_%s", time.Now().UnixNano(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = "0123456789abcdef"[time.Now().UnixNano()%16]
	}
	return string(b)
}
