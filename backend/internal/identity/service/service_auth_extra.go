package service

import (
	"context"
	"errors"
	"strings"
	"time"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
)

func (s *Service) VerifyEmail(ctx context.Context, tokenRaw, requestID string) error {
	tokenRaw = strings.TrimSpace(tokenRaw)
	if tokenRaw == "" {
		return httpxerrors.Validation([]response.FieldError{{Field: "token", Code: "REQUIRED", Message: "Token is required."}})
	}
	tok, err := s.Repo.ConsumeEmailActionToken(ctx, domain.TokenPurposeVerifyEmail, HashToken(tokenRaw), s.now())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return httpxerrors.New(400, httpxerrors.CodeValidation, "Invalid or expired token.")
		}
		return err
	}
	if err := s.Repo.MarkEmailVerified(ctx, tok.UserID, s.now()); err != nil {
		return err
	}
	actorID := tok.UserID
	_ = s.Audit.Log(ctx, &actorID, "customer", "auth.email.verify", "user", &tok.UserID, nil, map[string]any{"verified": true}, "", requestID)
	return nil
}

func (s *Service) ResendVerification(ctx context.Context, email string, requestID string) error {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return httpxerrors.Validation([]response.FieldError{{Field: "email", Code: "INVALID_FORMAT", Message: "Enter a valid email."}})
	}
	user, err := s.Repo.FindUserByEmail(ctx, email)
	if err == nil && !user.EmailVerified {
		_ = s.createEmailActionToken(ctx, user.ID, domain.TokenPurposeVerifyEmail)
		actorID := user.ID
		_ = s.Audit.Log(ctx, &actorID, auditActorType(user.Roles), "auth.email.resend_verification", "user", &user.ID, nil, nil, "", requestID)
	}
	// Generic success to avoid account enumeration
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, email, requestID string) error {
	email = normalizeEmail(email)
	if !validEmail(email) {
		// Generic 202 per spec to avoid account enumeration
		return nil
	}
	user, err := s.Repo.FindUserByEmail(ctx, email)
	if err == nil {
		_ = s.createEmailActionToken(ctx, user.ID, domain.TokenPurposeResetPassword)
		actorID := user.ID
		_ = s.Audit.Log(ctx, &actorID, auditActorType(user.Roles), "auth.password.forgot", "user", &user.ID, nil, nil, "", requestID)
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, tokenRaw, newPassword, requestID string) error {
	tokenRaw = strings.TrimSpace(tokenRaw)
	var fields []response.FieldError
	if tokenRaw == "" {
		fields = append(fields, response.FieldError{Field: "token", Code: "REQUIRED", Message: "Token is required."})
	}
	if err := validatePassword(newPassword); err != nil {
		fields = append(fields, response.FieldError{Field: "new_password", Code: "INVALID_FORMAT", Message: err.Error()})
	}
	if len(fields) > 0 {
		return httpxerrors.Validation(fields)
	}
	tok, err := s.Repo.ConsumeEmailActionToken(ctx, domain.TokenPurposeResetPassword, HashToken(tokenRaw), s.now())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return httpxerrors.New(400, httpxerrors.CodeValidation, "Invalid or expired token.")
		}
		return err
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.Repo.UpdatePasswordHash(ctx, tok.UserID, hash); err != nil {
		return err
	}
	actorID := tok.UserID
	_ = s.Audit.Log(ctx, &actorID, "system", "auth.password.reset", "user", &tok.UserID, nil, nil, "", requestID)
	return nil
}

func (s *Service) AdminOverview(ctx context.Context) (map[string]int, int, int, error) {
	return s.Repo.GetAdminOverview(ctx)
}

func (s *Service) BootstrapSuperAdmin(ctx context.Context, name, email, password, requestID string) (domain.User, bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Super Admin"
	}
	email = normalizeEmail(email)
	var fields []response.FieldError
	if !validEmail(email) {
		fields = append(fields, response.FieldError{Field: "email", Code: "INVALID_FORMAT", Message: "Valid SUPER_ADMIN_EMAIL is required."})
	}
	if err := validatePassword(password); err != nil {
		fields = append(fields, response.FieldError{Field: "password", Code: "INVALID_FORMAT", Message: err.Error()})
	}
	if len(fields) > 0 {
		return domain.User{}, false, httpxerrors.Validation(fields)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return domain.User{}, false, err
	}
	user, created, err := s.Repo.EnsureSuperAdmin(ctx, name, email, hash, s.now())
	if err != nil {
		return domain.User{}, false, err
	}
	actorType := "system"
	action := "admin.bootstrap.ensure"
	_ = s.Audit.Log(ctx, nil, actorType, action, "user", &user.ID, nil, map[string]any{"email": user.Email, "created": created, "super_admin": true}, "", requestID)
	// keep time import used in some build paths
	_ = time.Now
	return user, created, nil
}
