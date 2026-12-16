# VendorSaathi Environment and Secret Handling

This is a new implementation guide. It does not override `AGENTS.md`, `SECURITY.md`, `INTEGRATIONS.md` or the deployment specification.

## Profiles

| Profile | Value of `APP_ENV` | Purpose | Credential rules |
| --- | --- | --- | --- |
| Local development | `development` | Docker Postgres on `127.0.0.1:5434`, local Go API, landing and admin dev servers | Local-only placeholders; never use hosted/production data |
| Automated test | `test` | Unit tests plus throwaway/integration DB when `DATABASE_URL` is set | Synthetic credentials only; no provider calls unless explicitly stubbed |
| Demo / judging | `demo` | Reproducible dataset from `DEMO_DATA_v2.1.md` | Razorpay Test Mode only; synthetic identities/documents; demo reset guarded |
| Production | `production` | Render API with Supabase Postgres/Storage | Real secrets from a secret store only; no demo data; live payments require owner approval |

The backend must fail closed when a required value for the active profile is missing or malformed. It must never log secret values.

## Variable ownership

| Area | Variables | Client visibility |
| --- | --- | --- |
| HTTP/config | `APP_ENV`, `HTTP_PORT`, `PORT`, `LOG_LEVEL`, `CORS_ALLOWED_ORIGINS`, `API_PROXY_TARGET` | Public config only |
| Local database | `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST_PORT`, `DATABASE_URL`, `DB_MAX_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_QUERY_TIMEOUT` | Backend only |
| Supabase | `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_SERVICE_ROLE_KEY`, bucket names | Service-role key is backend only; anon key may be public if actually needed |
| Auth/session | `JWT_SIGNING_SECRET`, `SESSION_TTL`, `REFRESH_TTL` | Backend only |
| Google OAuth | `GOOGLE_OAUTH_CLIENT_ID`, `GOOGLE_OAUTH_CLIENT_SECRET`, `GOOGLE_OAUTH_REDIRECT_URL` | Client ID may be public; client secret is backend only |
| Razorpay | `RAZORPAY_ENVIRONMENT`, `LIVE_PAYMENTS_ENABLED`, `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET` | Key ID may be public; secrets backend only; Test Mode enforced outside production approval |
| OSM/OSRM | `OSRM_BASE_URL`, `OSRM_REQUEST_TIMEOUT`, `OSRM_MAX_RETRIES` | Backend only; empty URL means distance unavailable, never fabricated |
| OpenWeather | `OPENWEATHER_API_KEY`, `OPENWEATHER_BASE_URL`, `OPENWEATHER_REQUEST_TIMEOUT` | Backend only |
| Assistant | `ASSISTANT_ENABLED`, `ASSISTANT_API_KEY`, `ASSISTANT_PRIMARY_MODEL`, `ASSISTANT_FALLBACK_MODELS`, `ASSISTANT_REQUEST_TIMEOUT`, `ASSISTANT_MAX_RETRIES` | Backend only; canonical `ASSISTANT_*`; `GROQ_*` aliases accepted |
| Email | `EMAIL_PROVIDER`, `EMAIL_API_KEY`, `EMAIL_FROM_ADDRESS` | Backend only; verification/reset only, provider decision deferred |
| Jobs/demo | `WORKER_POLL_INTERVAL`, `WORKER_LEASE_DURATION`, `DEMO_RESET_ENABLED` | Backend only; demo reset disabled outside demo/development |

## Browser variables

Only `VITE_*` variables are exposed by Vite. They must contain public configuration only:

- `API_PROXY_TARGET` and `VITE_API_BASE_URL` for local proxying.
- `VITE_SITE_URL` for canonical links.
- Landing-only public metadata already documented in `development/landing/.env.example`.

Never place a database URL, service-role key, provider secret or signing secret in a `VITE_*` variable or Flutter asset. The Customer app and the shared Vendor & Delivery Agent app each keep their own environment-specific public configuration.

## Secret rules

1. `.env`, `.env.*` and private key/certificate files are ignored by Git; `.env.example` files are committed with placeholders only.
2. Secrets are injected into the backend process at runtime and redacted from logs.
3. Do not bake secrets into Docker images, build arguments, CI logs or mobile binaries.
4. Demo secrets must not work in production; production credentials must not be used in local or demo tests.
5. Razorpay remains in Test Mode until the owner explicitly approves live mode.
6. Assistant fallback may use only approved, eligible Groq models; no other hosted LLM provider and no silent paid inference path.

## Integration readiness

| Integration | Current status | Honest failure behaviour |
| --- | --- | --- |
| PostgreSQL | Local dev database configured | `/ready` fails when DB is unavailable |
| Supabase Storage | Credentials intentionally empty in templates | Uploads must remain unavailable until configured; no local path used as production URL |
| Razorpay | Test Mode template only | Do not create or verify payments without configured Test Mode credentials |
| OSRM | Endpoint intentionally empty | Return routing-unavailable error; never compute a straight-line fallback |
| OpenWeather | Key intentionally empty | Show weather unavailable; do not fabricate conditions |
| Google OAuth | Credentials intentionally empty | Disable Google sign-in; email/password path remains explicit |
| Groq assistant | Disabled by default (`ASSISTANT_ENABLED=false`) | Assistant unavailable until model eligibility and credentials are configured |
