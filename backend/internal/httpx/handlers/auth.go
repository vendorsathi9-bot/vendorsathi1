package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
)

type AuthHandler struct {
	Svc        *service.Service
	AppEnv     string
	RefreshTTL time.Duration
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		// Ignore client-supplied role/status/admin flags by not decoding them.
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	res, err := h.Svc.Register(r.Context(), req.Name, req.Email, req.Password, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	h.setRefreshCookie(w, res.RefreshToken, res.RefreshExpiresAt)
	response.JSON(w, r, http.StatusCreated, map[string]any{
		"user": map[string]any{
			"id":             res.User.ID,
			"name":           res.User.Name,
			"email":          res.User.Email,
			"email_verified": res.User.EmailVerified,
			"roles":          res.User.Roles,
		},
		"verification_required": res.VerificationRequired,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	tokens, err := h.Svc.Login(r.Context(), req.Email, req.Password, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	h.setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	response.JSON(w, r, http.StatusOK, map[string]any{
		"access_token": tokens.AccessToken,
		"token_type":   tokens.TokenType,
		"expires_in":   tokens.ExpiresIn,
		"user":         userPayload(tokens.User),
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("vs_refresh")
	if err != nil || strings.TrimSpace(c.Value) == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
		return
	}
	tokens, err := h.Svc.Refresh(r.Context(), c.Value, response.RequestID(r))
	if err != nil {
		h.clearRefreshCookie(w)
		httpxerrors.Write(w, r, err)
		return
	}
	h.setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	response.JSON(w, r, http.StatusOK, map[string]any{
		"access_token": tokens.AccessToken,
		"token_type":   tokens.TokenType,
		"expires_in":   tokens.ExpiresIn,
		"user":         userPayload(tokens.User),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("vs_refresh"); err == nil {
		_ = h.Svc.Logout(r.Context(), c.Value, response.RequestID(r))
	}
	h.clearRefreshCookie(w)
	response.JSON(w, r, http.StatusOK, map[string]any{"logged_out": true})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
		return
	}
	u, err := h.Svc.Me(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"user": userPayload(u)})
}

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if err := h.Svc.VerifyEmail(r.Context(), req.Token, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"email_verified": true})
}

func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if err := h.Svc.ResendVerification(r.Context(), req.Email, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusAccepted, map[string]any{"accepted": true})
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	_ = h.Svc.ForgotPassword(r.Context(), req.Email, response.RequestID(r))
	response.JSON(w, r, http.StatusAccepted, map[string]any{"accepted": true})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if err := h.Svc.ResetPassword(r.Context(), req.Token, req.NewPassword, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"password_reset": true})
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, value string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "vs_refresh",
		Value:    value,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.AppEnv == "production",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	})
}

func (h *AuthHandler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "vs_refresh", Value: "", Path: "/api/v1/auth", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: h.AppEnv == "production", MaxAge: -1, Expires: time.Unix(0, 0)})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // reject client role/status/admin fields on strict endpoints
	return dec.Decode(dst)
}

func userPayload(u domain.User) map[string]any {
	return map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "email_verified": u.EmailVerified, "roles": u.Roles}
}
