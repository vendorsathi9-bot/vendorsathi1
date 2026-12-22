package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/oauth"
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

// GoogleLoginRequest represents the Google login request
type GoogleLoginRequest struct {
	IDToken string `json:"id_token"`
}

// GoogleLoginResponse represents the Google login response
type GoogleLoginResponse struct {
	AccessToken      string          `json:"access_token"`
	TokenType        string          `json:"token_type"`
	ExpiresIn        int64           `json:"expires_in"`
	User             *domain.User    `json:"user"`
	IsNewUser        bool            `json:"is_new_user"`
	Error            string          `json:"error"`
	ErrorCode        string          `json:"error_code"`
}

// GoogleLogin handles Google OAuth 2.0 login
// The Flutter app sends the Google ID token, and the backend validates it
// and returns an authentication session
func (h *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}

	if req.IDToken == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing Google ID token."))
		return
	}

	// Get client ID from environment
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	if clientID == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Google OAuth not configured. Missing client ID."))
		return
	}

	// Validate the Google ID token
	claims, err := oauth.ValidateGoogleIDToken(req.IDToken, clientID)
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, fmt.Sprintf("Invalid Google identity token: %v", err)))
		return
	}

	// Use the Google email as the external identity
	email := claims.Email
	if email == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Google email not available."))
		return
	}
	email = strings.ToLower(strings.TrimSpace(email))

	// Check if a user with this email already exists (password-based)
	existingUser, err := h.Svc.Repo.FindUserByEmail(r.Context(), email)
	if err != nil {
		// User not found - this is a new Google user
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Google account not linked. Please complete registration via email/password or contact support."))
		return
	}

	// User exists - login them using existing credentials
	tokens, err := h.Svc.Login(r.Context(), existingUser.Email, "", "")
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, fmt.Sprintf("Failed to login: %v", err)))
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{
		"access_token": tokens.AccessToken,
		"token_type":   tokens.TokenType,
		"expires_in":   tokens.ExpiresIn,
		"user":         userPayload(existingUser),
	})
}

// GoogleLoginWithIDToken handles Google login with ID token - specialized flow
func (h *AuthHandler) GoogleLoginWithIDToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDToken string `json:"id_token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}

	if req.IDToken == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing Google ID token."))
		return
	}

	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	if clientID == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Google OAuth not configured. Missing client ID."))
		return
	}

	// Validate the Google ID token
	claims, err := oauth.ValidateGoogleIDToken(req.IDToken, clientID)
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, fmt.Sprintf("Invalid Google identity token: %v", err)))
		return
	}

	// Use the Google email as the external identity
	email := claims.Email
	if email == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Google email not available."))
		return
	}
	email = strings.ToLower(strings.TrimSpace(email))

	// Check if a user with this email already exists (password-based)
	existingUser, err := h.Svc.Repo.FindUserByEmail(r.Context(), email)
	if err != nil {
		// User not found - this is a new Google user
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Google account not linked. Please complete registration via email/password or contact support."))
		return
	}

	// User exists - login them
	tokens, err := h.Svc.Login(r.Context(), existingUser.Email, "", "")
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, fmt.Sprintf("Failed to login: %v", err)))
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{
		"access_token": tokens.AccessToken,
		"token_type":   tokens.TokenType,
		"expires_in":   tokens.ExpiresIn,
		"user":         userPayload(existingUser),
		"is_new_user":  false,
	})
}

// GoogleLoginBrowser initiates Google OAuth 2.0 login via browser redirect
func (h *AuthHandler) GoogleLoginBrowser(w http.ResponseWriter, r *http.Request) {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")

	if clientID == "" || redirectURL == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Google OAuth not configured. Missing client ID or redirect URI."))
		return
	}

	// Generate OAuth state for CSRF protection using the OAuth state manager
	stateMgr := oauth.NewOAuthStateManager()
	oauthState, err := stateMgr.GenerateState()
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Failed to generate OAuth state."))
		return
	}

	// Store the state in a cookie for later validation
	http.SetCookie(w, &http.Cookie{
		Name:     "vs_oauth_state",
		Value:    oauthState,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.AppEnv == "production",
		MaxAge:   600, // 10 minutes
	})

	// Build the Google OAuth consent screen URL
	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + url.Values{
		"client_id":    []string{clientID},
		"redirect_uri": []string{redirectURL},
		"response_type": []string{"code"},
		"scope":        []string{"openid profile email"},
		"state":        []string{oauthState},
		"include_granted_scopes": []string{"true"},
		"display":      []string{"page"},
	}.Encode()

	// Redirect the user to Google's consent screen
	http.Redirect(w, r, authURL, http.StatusFound)
}

// GoogleCallbackHandler handles the Google OAuth callback from the browser
func (h *AuthHandler) GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid callback format."))
		return
	}

	// Get the state from cookie and form
	cookieState, err := r.Cookie("vs_oauth_state")
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing OAuth state cookie."))
		return
	}
	formState := r.FormValue("state")
	if formState == "" || cookieState.Value != formState {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "OAuth state mismatch - possible CSRF attack."))
		return
	}

	// Get the authorization code
	authorizationCode := r.FormValue("code")
	if authorizationCode == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing authorization code."))
		return
	}

	// Exchange authorization code for tokens
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")

	if clientID == "" || clientSecret == "" || redirectURL == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Google OAuth not fully configured."))
		return
	}

	tokenResp, err := oauth.ExchangeAuthorizationCode(authorizationCode, clientID, clientSecret, redirectURL)
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, fmt.Sprintf("Failed to exchange authorization code: %v", err)))
		return
	}

	// Determine the user's email from the token response
	email := ""
	if tokenResp.VerifiedEmail {
		email = tokenResp.Email
	}
	if email == "" {
		email = strings.ToLower(strings.TrimSpace(tokenResp.Email))
	}

	// Check if user exists by email
	existingUser, err := h.Svc.Repo.FindUserByEmail(r.Context(), email)
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, fmt.Sprintf("Failed to check existing user: %v", err)))
		return
	}

	if existingUser.Email != "" {
		// User exists - login them
		tokens, err := h.Svc.Login(r.Context(), existingUser.Email, "", "")
		if err != nil {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, fmt.Sprintf("Failed to login: %v", err)))
			return
		}
		response.JSON(w, r, http.StatusOK, map[string]any{
			"access_token": tokens.AccessToken,
			"token_type":   tokens.TokenType,
			"expires_in":   tokens.ExpiresIn,
			"user":         userPayload(existingUser),
		})
	} else {
		// User doesn't exist - return error asking to complete registration
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Google account not linked. Please complete registration via email/password or contact support."))
	}
}

// userPayload creates a user payload map
func userPayload(u domain.User) map[string]any {
	return map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "email_verified": u.EmailVerified, "roles": u.Roles}
}

// decodeJSON decodes the JSON request body
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // reject client role/status/admin fields on strict endpoints
	return dec.Decode(dst)
}