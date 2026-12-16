# VendorSaathi Flutter Android apps

This directory contains exactly two independent Flutter Android projects:

| Project | Package / applicationId | Purpose |
|---|---|---|
| `customer_app/` | `com.vendorsaathi.customer` | Customer experience |
| `vendor_agent_app/` | `com.vendorsaathi.vendoragent` | One shared Vendor **and** Delivery Agent app with role-based shells |

There is no separate Vendor app and no separate Delivery Agent app. Admin web
tools are intentionally absent from both mobile apps.

## Architecture

Both projects use Riverpod state management and the same layering:

- `lib/app/` — app root, theme, role-mode controller (shared app only).
- `lib/core/network/` — `ApiClient` and typed `ApiException`; response envelopes
  `{data, meta}` and `{error, meta}` are normalized here.
- `lib/core/auth/` — token persistence, login/profile repository, auth controller.
- `lib/core/storage/` — secure access-token storage and local preferences.
- `lib/core/localization/` — locale controller backed by `shared_preferences`.
- `lib/core/accessibility/` — `ReadAloudService` seam and Tap-to-Read controller.
- `lib/core/widgets/` — loading, error, empty, retry, and honest placeholder states.
- `lib/features/` — onboarding, authentication, role shells, settings.
- `lib/l10n/` — ARB sources and generated localizations (`en`, `kn`, `hi`).

API calls are only made in `ApiClient` / `AuthRepository` / Riverpod controllers,
never in a widget `build` method. Authorization mode selection in the shared app
uses only roles returned by `GET /auth/me`; client-supplied role/vendor IDs and
local flags cannot grant access.

## Commands

Run commands from each project directory separately:

```bash
cd mobile/customer_app
flutter pub get
dart format --output=none --set-exit-if-changed .
flutter analyze
flutter test
flutter build apk --debug

cd ../vendor_agent_app
flutter pub get
dart format --output=none --set-exit-if-changed .
flutter analyze
flutter test
flutter build apk --debug
```

`flutter pub get` generates `lib/l10n/app_localizations*.dart` from the ARB files
(`flutter gen-l10n` configuration lives in `l10n.yaml`).

## API base URL

The API base URL comes from a Dart environment variable:

```bash
flutter run --dart-define=API_BASE_URL=http://10.0.2.2:8080/api/v1
flutter build apk --debug --dart-define=API_BASE_URL=https://api.example.test/api/v1
```

Default when not supplied: `http://10.0.2.2:8080/api/v1` (Android emulator host).
Use your machine's LAN IP or a reachable host for a physical device. No API key,
secret, or privileged role is embedded in either app.

## Authentication behaviour

- `POST /auth/login` stores only the returned `access_token` in
  `flutter_secure_storage`.
- `GET /auth/me` supplies the authoritative user and roles.
- The refresh cookie is HttpOnly and is **not** available to Flutter. There is
  no invented refresh flow. A 401 shows a clear re-login state and clears the
  stored access token.
- Server error codes/messages are normalized; sign-in failures deliberately use
  a generic localized message to avoid account enumeration.

## Localization and accessibility

- First launch shows language selection with English preselected; Kannada and
  Hindi are available. The choice is persisted locally and can be changed from
  Profile/Settings without logout.
- All user-facing copy is in `lib/l10n/*.arb` for all three languages.
- TalkBack is not intercepted. Tap-to-Read is a separate, optional, off-by-default
  preference with persisted stop and speech-rate controls. This slice ships a
  documented no-op `ReadAloudService` adapter: enabling the preference does not
  speak because no TTS adapter is installed. An adapter (for example one backed
  by `flutter_tts`) can be supplied through `readAloudServiceProvider` without
  changing call sites. Sensitive values are never passed to speech, and the
  AI Voice Assistant/Groq is not invoked.

## Known limitations

- No phone or address registration fields: only email/password sign-in is wired.
- No business modules are implemented yet. Home/Explore/Cart/Orders/Profile,
  vendor modules, and agent delivery modules show honest "not implemented yet"
  states; there are no fake products, orders, vendors, metrics, distances, or weather.
- No Google sign-in, email verification, password reset, OTP, or payment flows.
- No AI Voice Assistant tab, no Groq calls, no always-on listening, and no
  microphone permission request.
- Refresh-token handling is pending a cookie-aware client solution; until then
  session expiry requires sign-in again.
- The vendor/agent palette is **provisional**. PRD §5.3 defers the final vendor
  palette, so `app/theme/app_theme.dart` uses named semantic tokens with clearly
  marked provisional values. The Customer palette is the PRD-confirmed one.
- Account approval status, availability toggles, GPS, Udhaar, reports, and
  payments require backend endpoints and are not present in this slice.

## Tests

Tests use `http.MockClient` from `package:http/testing.dart` plus in-memory
token, preference, and speech fakes. They cover login success/failure, field
errors and network failure, `/auth/me` role routing, language persistence and
switching, Tap-to-Read off-by-default/sensitive-data behaviour, and cross-role
isolation in the shared app.
