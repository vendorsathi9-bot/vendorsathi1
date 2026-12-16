package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
)

type Service struct {
	Repo       repository.Repository
	Tokens     *TokenManager
	Audit      audit.Logger
	RefreshTTL time.Duration
	Now        func() time.Time
}

func New(repo repository.Repository, tokens *TokenManager, auditLogger audit.Logger, refreshTTL time.Duration) *Service {
	return &Service{Repo: repo, Tokens: tokens, Audit: auditLogger, RefreshTTL: refreshTTL, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

type RegisterResult struct {
	User                 domain.User
	VerificationRequired bool
	RefreshToken         string
	RefreshExpiresAt     time.Time
}

type AuthTokens struct {
	AccessToken      string
	TokenType        string
	ExpiresIn        int64
	User             domain.User
	RefreshToken     string
	RefreshExpiresAt time.Time
}

func (s *Service) Register(ctx context.Context, name, email, password, requestID string) (RegisterResult, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)
	var fields []response.FieldError
	if name == "" {
		fields = append(fields, response.FieldError{Field: "name", Code: "REQUIRED", Message: "Name is required."})
	}
	if !validEmail(email) {
		fields = append(fields, response.FieldError{Field: "email", Code: "INVALID_FORMAT", Message: "Enter a valid email."})
	}
	if err := validatePassword(password); err != nil {
		fields = append(fields, response.FieldError{Field: "password", Code: "INVALID_FORMAT", Message: err.Error()})
	}
	if len(fields) > 0 {
		return RegisterResult{}, httpxerrors.Validation(fields)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return RegisterResult{}, err
	}
	refreshRaw, err := NewOpaqueToken(32)
	if err != nil {
		return RegisterResult{}, err
	}
	refreshHash := HashToken(refreshRaw)
	refreshExp := s.now().Add(s.RefreshTTL)
	user, _, err := s.Repo.CreateUserWithPassword(ctx, domain.User{Name: name, Email: email}, hash, refreshHash, refreshExp)
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return RegisterResult{}, httpxerrors.New(409, httpxerrors.CodeConflict, "Email is already registered.")
		}
		return RegisterResult{}, err
	}
	// Verification token created, but no email provider configured. Do not expose token.
	_ = s.createEmailActionToken(ctx, user.ID, domain.TokenPurposeVerifyEmail)
	actorID := user.ID
	_ = s.Audit.Log(ctx, &actorID, "customer", "auth.register", "user", &user.ID, nil, map[string]any{"email": user.Email, "roles": user.Roles}, "", requestID)
	user.EmailVerified = false
	return RegisterResult{User: user, VerificationRequired: true, RefreshToken: refreshRaw, RefreshExpiresAt: refreshExp}, nil
}

func (s *Service) Login(ctx context.Context, email, password, requestID string) (AuthTokens, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || strings.TrimSpace(password) == "" {
		return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeInvalidCredentials, "Invalid credentials.")
	}
	user, pwHash, err := s.Repo.FindPasswordHashByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeInvalidCredentials, "Invalid credentials.")
		}
		return AuthTokens{}, err
	}
	ok, err := VerifyPassword(password, pwHash)
	if err != nil || !ok {
		return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeInvalidCredentials, "Invalid credentials.")
	}
	if user.Status == domain.StatusSuspended {
		return AuthTokens{}, httpxerrors.New(403, httpxerrors.CodeAccountSuspended, "Account is suspended.")
	}
	tokens, err := s.issueTokens(ctx, user)
	if err != nil {
		return AuthTokens{}, err
	}
	actorID := user.ID
	_ = s.Audit.Log(ctx, &actorID, auditActorType(user.Roles), "auth.login", "user", &user.ID, nil, nil, "", requestID)
	return tokens, nil
}

func (s *Service) Refresh(ctx context.Context, refreshTokenRaw, requestID string) (AuthTokens, error) {
	if strings.TrimSpace(refreshTokenRaw) == "" {
		return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeUnauthenticated, "Authentication required.")
	}
	oldHash := HashToken(refreshTokenRaw)
	newRaw, err := NewOpaqueToken(32)
	if err != nil {
		return AuthTokens{}, err
	}
	newHash := HashToken(newRaw)
	newExp := s.now().Add(s.RefreshTTL)
	sess, err := s.Repo.RotateSession(ctx, "", oldHash, newHash, newExp)
	if err != nil {
		if errors.Is(err, repository.ErrSessionRevoked) {
			_ = s.Repo.RevokeSessionFamilyByHash(ctx, oldHash)
			return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeUnauthenticated, "Session is no longer valid.")
		}
		if errors.Is(err, repository.ErrNotFound) {
			return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeUnauthenticated, "Authentication required.")
		}
		return AuthTokens{}, err
	}
	user, err := s.Repo.FindUserByID(ctx, sess.UserID)
	if err != nil {
		return AuthTokens{}, httpxerrors.New(401, httpxerrors.CodeUnauthenticated, "Authentication required.")
	}
	if user.Status == domain.StatusSuspended {
		_ = s.Repo.RevokeSessionByHash(ctx, newHash)
		return AuthTokens{}, httpxerrors.New(403, httpxerrors.CodeAccountSuspended, "Account is suspended.")
	}
	access, expiresIn, err := s.Tokens.IssueAccessToken(user.ID, user.Roles, s.now())
	if err != nil {
		return AuthTokens{}, err
	}
	actorID := user.ID
	_ = s.Audit.Log(ctx, &actorID, auditActorType(user.Roles), "auth.refresh", "session", &sess.ID, nil, nil, "", requestID)
	return AuthTokens{AccessToken: access, TokenType: "Bearer", ExpiresIn: expiresIn, User: user, RefreshToken: newRaw, RefreshExpiresAt: newExp}, nil
}

func (s *Service) Logout(ctx context.Context, refreshTokenRaw, requestID string) error {
	if strings.TrimSpace(refreshTokenRaw) == "" {
		return nil
	}
	hash := HashToken(refreshTokenRaw)
	if err := s.Repo.RevokeSessionByHash(ctx, hash); err != nil {
		return err
	}
	_ = s.Audit.Log(ctx, nil, "system", "auth.logout", "session", nil, nil, nil, "", requestID)
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (domain.User, error) {
	u, err := s.Repo.FindUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, httpxerrors.New(401, httpxerrors.CodeUnauthenticated, "Authentication required.")
	}
	if u.Status == domain.StatusSuspended {
		return domain.User{}, httpxerrors.New(403, httpxerrors.CodeAccountSuspended, "Account is suspended.")
	}
	return u, nil
}

func (s *Service) issueTokens(ctx context.Context, user domain.User) (AuthTokens, error) {
	refreshRaw, err := NewOpaqueToken(32)
	if err != nil {
		return AuthTokens{}, err
	}
	refreshHash := HashToken(refreshRaw)
	refreshExp := s.now().Add(s.RefreshTTL)
	if _, err := s.Repo.CreateSession(ctx, user.ID, refreshHash, refreshExp); err != nil {
		return AuthTokens{}, err
	}
	access, expiresIn, err := s.Tokens.IssueAccessToken(user.ID, user.Roles, s.now())
	if err != nil {
		return AuthTokens{}, err
	}
	return AuthTokens{AccessToken: access, TokenType: "Bearer", ExpiresIn: expiresIn, User: user, RefreshToken: refreshRaw, RefreshExpiresAt: refreshExp}, nil
}

func (s *Service) createEmailActionToken(ctx context.Context, userID, purpose string) error {
	raw, err := NewOpaqueToken(32)
	if err != nil {
		return err
	}
	_, err = s.Repo.CreateEmailActionToken(ctx, userID, purpose, HashToken(raw), s.now().Add(30*time.Minute))
	// Raw token intentionally not returned/logged; email provider not configured.
	return err
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validEmail(email string) bool {
	if email == "" || len(email) > 320 {
		return false
	}
	_, err := mail.ParseAddress(email)
	return err == nil && strings.Contains(email, "@")
}

func validatePassword(pw string) error {
	if len(pw) < 8 {
		return errors.New("Password must be at least 8 characters.")
	}
	if len(pw) > 128 {
		return errors.New("Password must be at most 128 characters.")
	}
	return nil
}

func auditActorType(roles []string) string {
	for _, r := range roles {
		if r == domain.RoleSuperAdmin {
			return "admin"
		}
	}
	for _, r := range roles {
		if r == domain.RoleVendor {
			return "vendor"
		}
		if r == domain.RoleDeliveryAgent {
			return "agent"
		}
	}
	return "customer"
}
