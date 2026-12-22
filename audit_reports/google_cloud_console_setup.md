# VendorSaathi — Google Cloud Console OAuth 2.0 Setup Guide

## Overview

This guide documents the Google Cloud Console configuration required for Google OAuth 2.0 integration in VendorSaathi. The implementation supports two authentication flows:

1. **Google ID-token authentication** — Flutter app sends Google ID token to `/auth/google` endpoint
2. **Browser-based OAuth authorization-code flow** — Redirect-based flow with CSRF state protection

## 1. OAuth Consent Screen

### Navigation
Google Cloud Console → Security → App authentication → OAuth consent screen

### Settings
| Field | Value | Requirement |
|---|---|---|
| **App name** | `VendorSaathi` | Required |
| **User support email** | `support@vendorsaathi.com` | Required |
| **Developer contact email** | `support@vendorsaathi.com` | Required |
| **User type** | `External` | Required for most cases |
| **Data linked to your organization** | Leave blank unless enterprise | Optional |

### Scopes
Add the following OAuth scopes:
- `profile` — Access basic profile information
- `email` — Access user's email address

### Testing
- **Testing mode**: Keep in testing mode during development
- **Test users**: Add developer email (`support@vendorsaathi.com`) as a test user
- **Publish**: Publish to production when ready for public use

## 2. Web Application OAuth Client

### Navigation
Google Cloud Console → Security → App authentication → Credentials → Create credentials → OAuth client ID

### Configuration
| Field | Value |
|---|---|
| **Application type** | Web application |
| **Name** | `VendorSaathi Web` |

### Authorized JavaScript Origins
These are the origins allowed to make API requests:

```
http://127.0.0.1:8080
http://localhost:8080
https://your-production-domain.com  # (replace with actual production domain)
```

### Authorized Redirect URIs
**Critical**: The exact redirect URI must match what the backend expects:

```
http://127.0.0.1:8080/api/v1/auth/google  (development)
http://10.0.2.2:8080/api/v1/auth/google    (Android emulator)
```

**Important**: The redirect URI path `/api/v1/auth/google` is derived from the VendorSaathi router configuration. Do not change this path.

### Which backend environment variables use this client
- `GOOGLE_OAUTH_CLIENT_ID` — used by both web and Android flows
- `GOOGLE_OAUTH_CLIENT_SECRET` — **required** for authorization-code flow (exchanging code for tokens)
- `GOOGLE_OAUTH_REDIRECT_URL` — must match authorized redirect URI

**Note**: The ID-token flow (Flutter → backend → Google validation) does NOT require the client secret. Only the authorization-code flow does.

## 3. Android OAuth Clients

### Required: Separate clients for each app

#### A. Customer Application

| Field | Value |
|---|---|
| **Android package name** | `com.vendorsaathi.customer` |
| **Android certificate** | Debug signing certificate (development) |
| **SHA-1 fingerprint** | `B8:D9:92:F5:69:02:85:08:F8:FF:AE:13:15:0F:46:F1:35:9F:6B:C6` |

**Debug signing instructions**:
1. Run: `keytool -list -keystore ~/.android/debug.keystore -alias androiddebugkey -storepass android -keypass android`
2. The SHA-1 fingerprint above will be displayed
3. Add this SHA-1 to the Google Cloud Console Android client

**Release signing instructions**:
- Generate a release keystore: `keytool -genkey -alias vendorSaathi -keyalg RSA -keysize 2048 -validity 9125 -keystore vendorSaathi.keystore`
- Export the release SHA-1: `keytool -list -keystore vendorSaathi.keystore -alias vendorSaathi`
- Add the release SHA-1 to a separate Android OAuth client for production

#### B. Vendor/Agent Application

| Field | Value |
|---|---|
| **Android package name** | `com.vendorsaathi.vendoragent` |
| **Android certificate** | Debug signing certificate (development) |
| **SHA-1 fingerprint** | `B8:D9:92:F5:69:02:85:08:F8:FF:AE:13:15:0F:46:F1:35:9F:6B:C6` **(same debug key)** |

**Note**: Both apps share the same debug SHA-1 since they likely use the same debug keystore. Release keys may differ.

**Debug signing instructions** (same as customer app):
1. Run: `keytool -list -keystore ~/.android/debug.keystore -alias androiddebugkey -storepass android -keypass android`
2. The SHA-1 fingerprint above will be displayed
3. Add this SHA-1 to the Google Cloud Console Android client for vendor_agent_app

### Whether separate Android OAuth clients are required
**YES** — Create two separate Android OAuth clients:
1. One for `com.vendorsaathi.customer` (Customer app)
2. One for `com.vendorsaathi.vendoragent` (Vendor/Agent app)

Each client will have its own `client_id`, but they can share the same `client_secret` if desired, or have separate secrets.

## 4. Required Credentials

### OAuth Client IDs to generate

| Credential | Type | Consumable by | Secret? |
|---|---|---|---|
| **Web client ID** | Web application | Backend (`GOOGLE_OAUTH_CLIENT_ID`) | No (public) |
| **Web client Secret** | Web application | Backend (`GOOGLE_OAUTH_CLIENT_SECRET`) | **Yes** (confidential) |
| **Android client ID (Customer)** | Android app | Flutter customer app (via `google_sign_in`) | No (public) |
| **Android client ID (Vendor)** | Android app | Flutter vendor_agent app (via `google_sign_in`) | No (public) |
| **Android client Secret (Optional)** | Android app | None directly (handled by backend) | Not required |

### Which credentials are public vs. confidential

| Credential | Public/Confidential | Where it's used |
|---|---|---|
| `GOOGLE_OAUTH_CLIENT_ID` | **Public** | Flutter apps (Android), embedded in app binary — safe to expose |
| `GOOGLE_OAUTH_CLIENT_SECRET` | **Confidential** | Backend only — must NOT be embedded in Flutter apps |
| Android `client_id` (from Google API Console) | **Public** | Used by `google_sign_in` package — safe to embed in Flutter |

### Is a Client Secret actually required?

**Yes**, for the **authorization-code flow** (browser-based OAuth):
- The backend exchanges the authorization code at `https://oauth2.googleapis.com/token`
- This exchange requires `client_id` AND `client_secret`
- Without client secret, the authorization-code flow cannot complete

**However**, for the **ID-token flow** (Flutter sends ID token to `/auth/google`):
- The backend validates the ID token's claims (issuer, audience, expiration, etc.)
- No signature verification is implemented in the current version (note: production should add JWKS verification)
- The client secret is not strictly needed for claim validation, but is needed if you want to implement full JWT signature verification later

**Recommendation**: Generate the client secret and use it for the authorization-code flow. The ID-token flow can work without it, but having both flows supported requires the secret.

## 5. Environment Configuration

### Environment-variable mapping table

| Variable | Source | Consumable by | Secret? | Location |
|---|---|---|---|---|
| `GOOGLE_OAUTH_CLIENT_ID` | Google Cloud Console → Web OAuth client → Client ID | Backend, Flutter apps (via `google_sign_in`) | No (public) | `backend/.env` or root `.env` |
| `GOOGLE_OAUTH_CLIENT_SECRET` | Google Cloud Console → Web OAuth client → Client secret | Backend only | **Yes** (confidential) | `backend/.env` only — never in Flutter |
| `GOOGLE_OAUTH_REDIRECT_URL` | Google Cloud Console → OAuth client → Authorized redirect URI | Backend | No (public) | `backend/.env` or root `.env` |

### Placement instructions

1. **Root `.env.example`** (already present — see above):
   - `GOOGLE_OAUTH_CLIENT_ID=` — add your web client ID
   - `GOOGLE_OAUTH_CLIENT_SECRET=` — add your web client secret
   - `GOOGLE_OAUTH_REDIRECT_URL=` — add `http://127.0.0.1:8080/api/v1/auth google`

2. **Backend `.env`** (create if not exists):
   - Same three variables — the backend reads these via `os.Getenv()`

3. **Flutter configuration**:
   - `GOOGLE_OAUTH_CLIENT_ID` can be embedded in Flutter apps (it's public)
   - `GOOGLE_OAUTH_CLIENT_SECRET` **MUST NOT** be embedded in Flutter apps
   - The Flutter apps use the `google_sign_in` package, which gets the client ID from the Android/Apple native OAuth configuration, not from environment variables

## 6. Security Precautions

### Do's
- ✅ Keep `GOOGLE_OAUTH_CLIENT_SECRET` in backend `.env` only
- ✅ Use `http://127.0.0.1:8080/api/v1/auth google` for development redirect URI
- ✅ Use `http://10.0.2.2:8080/api/v1/auth google` for Android emulator
- ✅ Add developer email as test user in Google Cloud Console
- ✅ Use External user type for OAuth consent screen (unless organization-scoped)
- ✅ Add both `profile` and `email` scopes
- ✅ Create separate Android OAuth clients for each app package name
- ✅ Add debug SHA-1 fingerprint for both apps (`B8:D9:92:F5:69:02:85:08:F8:FF:AE:13:15:0F:46:F1:35:9F:6B:C6`)

### Don'ts
- ❌ Never commit `.env` files with real credentials to version control
- ❌ Never embed `GOOGLE_OAUTH_CLIENT_SECRET` in Flutter app code or ARB files
- ❌ Do not use `localhost` as redirect URI — use `127.0.0.1` (some Android configurations reject localhost)
- ❌ Do not forget to add test users in Google Cloud Console testing mode
- ❌ Do not use the same OAuth client for both Customer and Vendor apps (use separate Android clients)
- ❌ Do not change the redirect URI path `/api/v1/auth/google` — it's derived from the router

## 7. Checklist: Values to Obtain from Google Cloud Console

### OAuth Consent Screen
- [ ] App name: `VendorSaathi`
- [ ] User support email: `support@vendorsaathi.com`
- [ ] Developer contact email: `support@vendorsaathi.com`
- [ ] User type: `External`
- [ ] Scopes: `profile`, `email`
- [ ] Testing mode: Enabled (during development)
- [ ] Test users: `support@vendorsaathi.com` added

### Web Application OAuth Client
- [ ] Client name: `VendorSaathi Web`
- [ ] Authorized JavaScript origins: `http://127.0.0.1:8080`, `http://localhost:8080`
- [ ] Authorized redirect URI: `http://127.0.0.1:8080/api/v1/auth/google`

### Android OAuth Clients
- [ ] Customer Android client:
  - [ ] Package name: `com.vendorsaathi.customer`
  - [ ] SHA-1 fingerprint: `B8:D9:92:F5:69:02:85:08:F8:FF:AE:13:15:0F:46:F1:35:9F:6B:C6`
- [ ] Vendor/Agent Android client:
  - [ ] Package name: `com.vendorsaathi.vendoragent`
  - [ ] SHA-1 fingerprint: `B8:D9:92:F5:69:02:85:08:F8:FF:AE:13:15:0F:46:F1:35:9F:6B:C6`

### Credentials
- [ ] Web client ID generated
- [ ] Web client secret generated
- [ ] Both Android client IDs generated

### Environment Variables
- [ ] `GOOGLE_OAUTH_CLIENT_ID` set in root `.env`
- [ ] `GOOGLE_OAUTH_CLIENT_SECRET` set in backend `.env` only
- [ ] `GOOGLE_OAUTH_REDIRECT_URL` set in root `.env` as `http://127.0.0.1:8080/api/v1/auth/google`

### Flutter Setup
- [ ] `google_sign_in: ^6.2.1` added to both pubspec.yaml files
- [ ] Android native configuration completed (SHA-1 fingerprints in Google Cloud Console)
- [ ] iOS native configuration completed (if targeting iOS)
- [ ] `flutter pub get` run for both apps
- [ ] Apps rebuilt and reinstalled on emulator/device

## Flow Summary

### ID-token Flow (Current Implementation)
```
Flutter App
  │
  ├── signInWithGoogle() → google_signIn.signIn()
  │       ↓
  │   Obtains Google ID token
  │       ↓
  │   POST /auth/google  { "id_token": "<token>" }
  │       ↓
  │   Backend validates:
  │   │   • Issuer: accounts.google.com / https://accounts.google.com
  │   │   • Audience: matches GOOGLE_OAUTH_CLIENT_ID
  │   │   • Expiration: exp claim is future
  │   │   • Subject: sub claim is non-empty
  │   │   • Email verified: email_verified claim is true
  │   │   • Checks if user exists by email in database
  │   ↓
  │   If user exists → login with existing credentials, issue JWT
  │   If user new → return: "Google account not linked. Please complete registration via email/password or contact support."
  ↓
  JWT session issued with user payload and roles
```

### Authorization-Code Flow (Requires Client Secret)
```
User clicks "Continue with Google" → Browser opens → Google Consent Screen
  │
  │   OAuth state generated → stored in HttpOnly cookie → redirected to Google
  │   ↓
  │   User grants permissions → redirected to redirect_uri with authorization code
  │   ↓
  │   Backend exchanges code + client_id + client_secret + redirect_uri
  │   ↓   at https://oauth2.googleapis.com/token
  │   ↓
  │   Receives: id_token, access_token, refresh_token
  │   ↓
  │   Backend validates id_token claims (same as ID-token flow)
  │   ↓
  │   User authenticated, JWT session issued
```

---

*This guide is based on the actual VendorSaathi implementation. All package names, fingerprints, and URIs are derived from the existing project configuration. Do not modify existing authentication code or database schema.*
