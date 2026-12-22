package oauth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Google ID Token claims
type GoogleClaims struct {
	Issuer     string   `json:"iss"`
	Name       string   `json:"name"`
	Subject    string   `json:"sub"`
	Email      string   `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Audience   string   `json:"aud"`
	Expiry     int64    `json:"exp"`
	IssuedAt   int64    `json:"iat"`
}

// Identity represents a Google identity
type Identity struct {
	ID        string `json:"sub"`
	Email     string `json:"email"`
	Verified  bool   `json:"verified"`
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
}

// GoogleTokenResponse represents the Google token info response
type GoogleTokenResponse struct {
	Sub         string `json:"sub"`
	Email       string `json:"email"`
	VerifiedEmail bool  `json:"verified_email"`
	Issuer      string `json:"iss"`
	Audience    string `json:"aud"`
	Expired     bool   `json:"expired"`
}

// ClientConfig holds Google OAuth client configuration
type ClientConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// NewClientConfig reads Google OAuth config from environment
func NewClientConfig() *ClientConfig {
	return &ClientConfig{
		ClientID:     os.Getenv("GOOGLE_OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_OAUTH_REDIRECT_URL"),
	}
}

// ValidateGoogleIDToken validates a Google ID token's claims.
// THIS IMPLEMENTATION VALIDATES TOKEN STRUCTURE AND CLAIMS but does NOT
// verify the JWT cryptographic signature. For production, implement JWKS
// signature verification by fetching Google's public keys from
// https://www.googleapis.com/oauth2/v1/certs and validating the token
// signature using the appropriate RSA key.
//
// Validates:
//   - Token format (3 parts separated by dots)
//   - Issuer: must be accounts.google.com or https://accounts.google.com
//   - Audience: must match the provided clientID
//   - Expiration: exp claim must be in the future
//   - Subject: sub claim must be non-empty
//   - Email verification: email_verified claim must be true
func ValidateGoogleIDToken(idToken string, clientID string) (*GoogleClaims, error) {
	claims := &GoogleClaims{}

	// Parse the JWT token - split into parts
	parts := strings.SplitN(idToken, ".", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid Google ID token format: expected 3 parts separated by dots")
	}

	// Decode the payload (second part)
	payloadB64 := parts[1]
	// Add padding if needed
	padding := (4 - len(payloadB64) % 4) % 4
	payloadB64 += strings.Repeat("=", padding)

	// Decode using standard base64 with raw URL encoding
	payloadBytes, err := base64.URLEncoding.DecodeString(payloadB64)
	if err != nil {
		// Try raw URL encoding
		payloadBytes, err = base64.RawURLEncoding.DecodeString(payloadB64)
		if err != nil {
			return nil, fmt.Errorf("failed to decode Google ID token payload: %w", err)
		}
	}

	if err := json.Unmarshal(payloadBytes, claims); err != nil {
		return nil, fmt.Errorf("failed to parse Google ID token payload: %w", err)
	}

	// Validate issuer
	if claims.Issuer != "accounts.google.com" && claims.Issuer != "https://accounts.google.com" {
		return nil, fmt.Errorf("invalid Google issuer: %s", claims.Issuer)
	}

	// Validate audience
	if claims.Audience != clientID {
		return nil, fmt.Errorf("invalid Google audience: expected %s, got %s", clientID, claims.Audience)
	}

	// Validate expiration
	if claims.Expiry < time.Now().Unix() {
		return nil, fmt.Errorf("Google ID token has expired")
	}

	// Validate subject
	if claims.Subject == "" {
		return nil, fmt.Errorf("Google ID token missing subject identifier")
	}

	// Validate email verification
	if !claims.EmailVerified {
		return nil, fmt.Errorf("Google email is not verified")
	}

	return claims, nil
}

// ExchangeAuthorizationCode exchanges an authorization code for tokens
func ExchangeAuthorizationCode(code string, clientID, clientSecret, redirectURL string) (*GoogleTokenResponse, error) {
	data := url.Values{
		"code":          []string{code},
		"client_id":     []string{clientID},
		"client_secret": []string{clientSecret},
		"redirect_uri":  []string{redirectURL},
		"grant_type":    []string{"authorization_code"},
	}

	resp, err := http.PostForm("https://oauth2.googleapis.com/token", data)
	if err != nil {
		return nil, fmt.Errorf("failed to contact Google token endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google token endpoint returned status %d", resp.StatusCode)
	}

	var result GoogleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse Google token response: %w", err)
	}

	return &result, nil
}

// OAuthState represents a one-time use OAuth state
type OAuthState struct {
	Value     string
	Expiry    time.Time
	Used      bool
	UsedFor   string // userID who used it
}

// OAuthStateManager manages one-time use OAuth states
type OAuthStateManager struct {
	states map[string]*OAuthState
}

// NewOAuthStateManager creates a new OAuth state manager
func NewOAuthStateManager() *OAuthStateManager {
	return &OAuthStateManager{
		states: make(map[string]*OAuthState),
	}
}

// GenerateState generates a random OAuth state value for CSRF protection
func (m *OAuthStateManager) GenerateState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	state := base64.RawURLEncoding.EncodeToString(b)
	m.states[state] = &OAuthState{
		Value:  state,
		Expiry: time.Now().Add(10 * time.Minute),
	}
	return state, nil
}

// ValidateState validates an OAuth state and marks it as used
func (m *OAuthStateManager) ValidateState(state string, userID string) error {
	s, ok := m.states[state]
	if !ok {
		return fmt.Errorf("invalid OAuth state")
	}
	if time.Now().After(s.Expiry) {
		delete(m.states, state)
		return fmt.Errorf("OAuth state has expired")
	}
	if s.Used {
		delete(m.states, state)
		return fmt.Errorf("OAuth state has already been used")
	}
	s.Used = true
	s.UsedFor = userID
	return nil
}

// RevokeState revokes an OAuth state
func (m *OAuthStateManager) RevokeState(state string) {
	delete(m.states, state)
}