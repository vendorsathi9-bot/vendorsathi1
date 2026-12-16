package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrSessionRevoked = errors.New("session revoked")
)

type Repository interface {
	CreateUserWithPassword(ctx context.Context, user domain.User, passwordHash, refreshTokenHash string, refreshExpiresAt time.Time) (domain.User, domain.Session, error)
	FindUserByEmail(ctx context.Context, email string) (domain.User, error)
	FindUserByID(ctx context.Context, id string) (domain.User, error)
	FindPasswordHashByEmail(ctx context.Context, email string) (domain.User, string, error)
	CreateSession(ctx context.Context, userID, refreshTokenHash string, expiresAt time.Time) (domain.Session, error)
	FindActiveSessionByHash(ctx context.Context, refreshTokenHash string) (domain.Session, error)
	RotateSession(ctx context.Context, sessionID, oldHash, newHash string, newExpiresAt time.Time) (domain.Session, error)
	RevokeSessionByHash(ctx context.Context, refreshTokenHash string) error
	RevokeSessionFamilyByHash(ctx context.Context, refreshTokenHash string) error
	CreateEmailActionToken(ctx context.Context, userID, purpose, tokenHash string, expiresAt time.Time) (domain.EmailActionToken, error)
	ConsumeEmailActionToken(ctx context.Context, purpose, tokenHash string, now time.Time) (domain.EmailActionToken, error)
	MarkEmailVerified(ctx context.Context, userID string, at time.Time) error
	UpdatePasswordHash(ctx context.Context, userID, passwordHash string) error
	EnsureSuperAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (domain.User, bool, error)
	GetAdminOverview(ctx context.Context) (map[string]int, int, int, error)
}
