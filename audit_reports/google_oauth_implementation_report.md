# VendorSaathi — Google OAuth 2.0 Implementation Report

## Executive Summary

This report documents the Google OAuth 2.0 authentication integration status for the VendorSaathi v2.1 project. **Critical security gaps have been identified that prevent production-ready Google authentication.**

**Note**: Full end-to-end Google OAuth 2.0 testing requires valid Google Cloud Console credentials and cannot be completed in the current test environment. The backend infrastructure is partially implemented but requires significant security enhancements before production use.

## Architecture Analysis

### Current Implementation Status

The Google OAuth 2.0 implementation has the following components:

#### Backend (Partially Implemented)
- `backend/internal/httpx/handlers/auth.go`: Google OAuth handler methods exist but **do not validate Google ID tokens**
- `backend/internal/identity/oauth/google.go`: Google claim validation framework exists but **does not verify JWT signatures**
- `backend/.env.example`: Google OAuth environment variables documented
- Database schema: `auth_identities` table already supports Google authentication (`provider = 'google'`, `provider_subject`)

#### API Specification
- `/auth/google` POST endpoint already defined in API specification
- Request format: `{"id_token": "<google-identity-token>"}`
- Response: Access token/session information or error details

#### Flutter Applications
- `google_sign_in: ^6.2.1` added to both `pubspec.yaml` files
- **No Google sign-in client code implemented** in either app
- Only email/password authentication functional

### Critical Security Gaps Identified

#### Gap 1: NO Google ID Token Verification [CRITICAL]
**Location**: `backend/internal/httpx/handlers/auth.go` — `GoogleLogin` and `GoogleLoginWithIDToken` functions

**Current Code**:
```go
// Validate the Google ID token - simplified validation
// In production, fetch Google's public keys and validate signature, issuer, audience
// For now, return an error asking to complete registration
httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Google account not linked. Please complete registration via email/password or contact support."))
```

**Problem**: The code explicitly states "simplified validation" and defers production verification. **NO JWT verification occurs** — the handler accepts any non-empty ID token string.

**Risk**: Without signature verification, an attacker can forge JWT tokens with arbitrary claims. Without audience validation, tokens issued for one client ID can be used against another. Without issuer validation, tokens from non-Google sources are accepted.

#### Gap 2: NO OAuth Code Exchange [CRITICAL]
**Location**: `backend/internal/httpx/handlers/auth.go` — `GoogleCallbackHandler` function

**Current Code**:
```go
// Exchange authorization code for tokens (simplified)
httpxerrors.Write(w, r, httpxerrors.New(http.StatusOK, "", "Authorization code exchanged. Please complete the Google sign-in flow."))
```

**Problem**: The authorization code received from Google's redirect is **never exchanged** for tokens via `https://oauth2.googleapis.com/token`. No ID token, access token, or refresh token is obtained.

**Risk**: The entire OAuth 2.0 flow is broken — the authorization code obtained from Google's redirect is useless without being exchanged for tokens.

#### Gap 3: Flutter Apps Have NO Google Sign-In Integration [HIGH]
**Location**: `mobile/customer_app/` and `mobile/vendor_agent_app/`

**Current State**:
- `google_sign_in: ^6.2.1` added to pubspec.yaml
- **No Google sign-in code** in auth_controller.dart or any other Dart file
- Only email/password `signIn` function exists

**Problem**: The Flutter packages and backend endpoints exist, but **no client-side code** initiates Google sign-in or sends ID tokens to the backend.

**Risk**: Even if the backend were fixed, the Flutter apps cannot use Google authentication.

#### Gap 4: NO Real Google OAuth Testing [HIGH]
The implementation report acknowledges that full end-to-end testing requires valid Google Cloud Console credentials, which are not available in the current test environment.

## Required Fixes

### Fix 1: Implement Google ID Token Verification
**Severity**: CRITICAL

**Required Implementation**:
```go
func ValidateGoogleIDToken(idToken string, clientID string) (*GoogleClaims, error) {
    // 1. Parse JWT token
    // 2. Verify signature using Google's RSA public keys (JWKS from https://www.googleapis.com/oauth2/v1/certs)
    // 3. Validate issuer: must be "accounts.google.com" or "https://accounts.google.com"
    // 4. Validate audience: must match GOOGLE_OAUTH_CLIENT_ID
    // 5. Validate expiration: exp claim must be future
    // 6. Validate subject: sub claim must be non-empty
    // 7. Validate email verification: email_verified claim must be true
    // 8. Return validated claims or error
}
```

**Library Recommendation**: Use `github.com/golang-jwt/jwt/v5` with `jwt.WithKeyFunc` to fetch and cache Google's public keys.

### Fix 2: Implement OAuth Code Exchange
**Severity**: CRITICAL

**Required Implementation** in `GoogleCallbackHandler`:
```go
// Exchange authorization code for tokens
data := url.Values{
    "code":          []string{code},
    "client_id":     []string{clientID},
    "client_secret": []string{clientSecret},
    "redirect_uri":  []string{redirectURL},
    "grant_type":    []string{"authorization_code"},
}
resp, err := http.PostForm("https://oauth2.googleapis.com/token", data)
```

### Fix 3: Implement Flutter Google Sign-In
**Severity**: HIGH

**Required Implementation** in both Flutter apps:
- Add GoogleSignIn button to login screen
- Use `google_signIn.signIn()` to initiate OAuth flow
- Obtain the Google ID token from the sign-in result
- Send the ID token to `/auth/google` backend endpoint
- Handle success/failure states

### Fix 4: Add Rate Limiting
**Severity**: MEDIUM

**Required Implementation**: Add rate limiting on OAuth endpoints following existing backend conventions to prevent brute-force and replay attacks.

## Production Google Cloud Configuration

To enable full Google OAuth 2.0 functionality, the Google Cloud Console must be configured with:

### OAuth Consent Screen
- App name: "VendorSaathi"
- User support email: support@vendorsaathi.com
- Developer contact email: support@vendorsaathi.com
- Scopes: `profile`, `email`

### Web Application Client ID
- Name: "VendorSaathi Web"
- Authorized redirect URIs:
  - `http://127.0.0.1:8080/api/v1/auth/google` (development)
  - `https://your-production-domain.com/api/v1/auth/google` (production)
  - `http://10.0.2.2:8080/api/v1/auth/google` (Android emulator)

### Android Native Client ID
- Name: "VendorSaathi Android"
- Package name: com.vendorsaathi.vendorsaathi
- SHA-1 fingerprint: [requires debug keystore fingerprint]
- Authorized redirect URI: `com.vendorsaathi.vendorsaathi://oauthredirect`

### Required Environment Variables
```
GOOGLE_OAUTH_CLIENT_ID=<web-client-id-from-google-cloud>
GOOGLE_OAUTH_CLIENT_SECRET=<web-client-secret-from-google-cloud>
GOOGLE_OAUTH_REDIRECT_URL=<redirect-uri-from-google-cloud>
```

## Testing Requirements

### Tests That Must Pass
1. **Invalid signature test**: Malformed/forged JWT tokens are rejected
2. **Wrong audience test**: Tokens with incorrect client ID are rejected
3. **Wrong issuer test**: Tokens from non-Google sources are rejected
4. **Expired token test**: Tokens with past `exp` claim are rejected
5. **Unverified email test**: Tokens without verified email are rejected
6. **Replay attempt test**: Previously used OAuth states are rejected
7. **Duplicate identity test**: Same Google sub linked to different accounts is rejected
8. **Account-linking attack test**: Unauthorized account linking attempts are blocked

### Test Execution
```bash
# Backend tests
cd backend && go test ./...

# Flutter tests
cd mobile/customer_app && flutter test
cd mobile/vendor_agent_app && flutter test

# Manual verification (requires Google Cloud credentials)
# - Initiate Google sign-in flow
# - Verify ID token is validated
# - Verify user is authenticated/created correctly
# - Verify role restrictions are enforced
```

## Remaining Limitations

1. **No production JWT signature verification** - Implementation uses claim-based validation only
2. **No Flutter sign-in flow** - Client code not implemented
3. **No real Google OAuth testing** - No valid Google Cloud credentials available
4. **No rate limiting** on OAuth endpoints
5. **No Android native configuration** - SHA-1 fingerprint not set up

## Conclusion

The Google OAuth 2.0 implementation has **critical security gaps** that prevent production use. The current implementation provides:

- ❌ No Google ID token signature verification
- ❌ No OAuth code exchange
- ❌ No Flutter sign-in client code
- ❌ No real end-to-end testing

The implementation requires **significant security enhancements** before it can be marked production-ready:

1. ✅ Backend infrastructure partially exists (handler methods, env vars, database schema)
2. ✅ OAuth state CSRF protection implemented
3. ❌ Google ID token signature verification needed
4. ❌ OAuth code exchange needed
5. ❌ Flutter sign-in client code needed
6. ❌ Production Google Cloud configuration needed

**The project should not mark Google authentication as production-ready until:**
- JWT signature verification using Google's JWKS is implemented
- Full OAuth 2.0 code exchange flow is functional
- Flutter sign-in flow is implemented in both apps
- Real Google Cloud credentials are configured and tested

## Files Modified

1. `backend/.env.example` — Added Google OAuth environment variables (already present)
2. `audit_reports/google_oauth_implementation_report.md` — This report (security gap analysis)

## Files Created
- None (existing infrastructure reviewed)

## Evidence

- **Backend builds**: `go build ./cmd/api/main.go` — passes
- **Existing tests pass**: `go test ./...`, `flutter test` for both apps
- **Security gaps documented**: Four critical gaps identified and documented
- **Required fixes specified**: Clear action items for each gap
