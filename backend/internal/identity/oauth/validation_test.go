package oauth

import (
	"encoding/base64"
	"strings"
	"testing"
)

// makeJWTToken creates a JWT token from a JSON payload string.
// The payload is base64url encoded and combined with a header and fake signature.
func makeJWTToken(payloadString string) string {
	// Base64url encode the payload
	payloadB64 := base64.RawURLEncoding.EncodeToString([]byte(payloadString))
	// Add padding if needed
	padding := (4 - len(payloadB64) % 4) % 4
	payloadB64 += strings.Repeat("=", padding)

	// Header: JWT header specifying RS256 algorithm
	header := `{"alg":"RS256","typ":"JWT"}`
	headerB64 := base64.RawURLEncoding.EncodeToString([]byte(header))
	headerPadding := (4 - len(headerB64) % 4) % 4
	headerB64 += strings.Repeat("=", headerPadding)

	// Return JWT: header.payload.signature
	return headerB64 + "." + payloadB64 + "." + "fakesignature1234567890abcdef"
}

func TestValidateGoogleIDToken_WrongIssuer(t *testing.T) {
	clientID := "test-client-id"

	// Token with wrong issuer
	payload := `{"iss":"not-google.com","sub":"123456789012345678901","email":"test@example.com","email_verified":true,"aud":"test-client-id","exp":9999999999,"iat":9999999999}`
	idToken := makeJWTToken(payload)

	_, err := ValidateGoogleIDToken(idToken, clientID)
	if err == nil {
		t.Error("Expected error for wrong issuer, got nil")
	}
	if !strings.Contains(err.Error(), "issuer") {
		t.Errorf("Expected 'issuer' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_WrongAudience(t *testing.T) {
	clientID := "correct-client-id"

	// Token with wrong audience
	payload := `{"iss":"accounts.google.com","sub":"123456789012345678901","email":"test@example.com","email_verified":true,"aud":"wrong-client-id","exp":9999999999,"iat":9999999999}`
	idToken := makeJWTToken(payload)

	_, err := ValidateGoogleIDToken(idToken, clientID)
	if err == nil {
		t.Error("Expected error for wrong audience, got nil")
	}
	if !strings.Contains(err.Error(), "audience") {
		t.Errorf("Expected 'audience' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_ExpiredToken(t *testing.T) {
	clientID := "test-client-id"

	// Token with past expiry
	payload := `{"iss":"accounts.google.com","sub":"123456789012345678901","email":"test@example.com","email_verified":true,"aud":"test-client-id","exp":1,"iat":1}`
	idToken := makeJWTToken(payload)

	_, err := ValidateGoogleIDToken(idToken, clientID)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("Expected 'expired' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_EmptySubject(t *testing.T) {
	clientID := "test-client-id"

	// Token with empty subject
	payload := `{"iss":"accounts.google.com","sub":"","email":"test@example.com","email_verified":true,"aud":"test-client-id","exp":9999999999,"iat":9999999999}`
	idToken := makeJWTToken(payload)

	_, err := ValidateGoogleIDToken(idToken, clientID)
	if err == nil {
		t.Error("Expected error for empty subject, got nil")
	}
	if !strings.Contains(err.Error(), "subject") {
		t.Errorf("Expected 'subject' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_UnverifiedEmail(t *testing.T) {
	clientID := "test-client-id"

	// Token with unverified email
	payload := `{"iss":"accounts.google.com","sub":"123456789012345678901","email":"test@example.com","email_verified":false,"aud":"test-client-id","exp":9999999999,"iat":9999999999}`
	idToken := makeJWTToken(payload)

	_, err := ValidateGoogleIDToken(idToken, clientID)
	if err == nil {
		t.Error("Expected error for unverified email, got nil")
	}
	if !strings.Contains(err.Error(), "verified") {
		t.Errorf("Expected 'verified' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_EmptyToken(t *testing.T) {
	clientID := "test-client-id"

	_, err := ValidateGoogleIDToken("", clientID)
	if err == nil {
		t.Error("Expected error for empty token, got nil")
	}
	if !strings.Contains(err.Error(), "format") {
		t.Errorf("Expected 'format' in error, got: %v", err)
	}
}

func TestValidateGoogleIDToken_MalformedToken(t *testing.T) {
	clientID := "test-client-id"

	_, err := ValidateGoogleIDToken("not-a-jwt", clientID)
	if err == nil {
		t.Error("Expected error for malformed token, got nil")
	}
	if !strings.Contains(err.Error(), "format") {
		t.Errorf("Expected 'format' in error, got: %v", err)
	}
}

func TestOAuthStateManager_GenerateState(t *testing.T) {
	manager := NewOAuthStateManager()
	state, err := manager.GenerateState()
	if err != nil {
		t.Fatalf("GenerateState should not error: %v", err)
	}
	if state == "" {
		t.Error("GenerateState should return non-empty state")
	}
}

func TestOAuthStateManager_ValidateState(t *testing.T) {
	manager := NewOAuthStateManager()
	state, _ := manager.GenerateState()

	// Validate the state
	err := manager.ValidateState(state, "user123")
	if err != nil {
		t.Fatalf("ValidateState should succeed for valid state: %v", err)
	}
}

func TestOAuthStateManager_ValidateState_Used(t *testing.T) {
	manager := NewOAuthStateManager()
	state, _ := manager.GenerateState()

	// Use the state twice - second should fail
	err1 := manager.ValidateState(state, "user123")
	if err1 != nil {
		t.Fatalf("First ValidateState should succeed: %v", err1)
	}

	// Second use should fail
	err2 := manager.ValidateState(state, "user123")
	if err2 == nil {
		t.Error("Second ValidateState should fail (already used)")
	}
	if !strings.Contains(err2.Error(), "already been used") {
		t.Errorf("Expected 'already been used' error, got: %v", err2)
	}
}

func TestOAuthStateManager_RevokeState(t *testing.T) {
	manager := NewOAuthStateManager()
	state, _ := manager.GenerateState()

	// Revoke the state
	manager.RevokeState(state)

	// After revocation, ValidateState should fail
	err := manager.ValidateState(state, "user123")
	if err == nil {
		t.Error("ValidateState should fail after revocation")
	}
}