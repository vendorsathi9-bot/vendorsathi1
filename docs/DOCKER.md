# VendorSaathi Docker and Containerization Specification

**Document:** `DOCKER.md`  
**Product:** VendorSaathi  
**Specification baseline:** Product PRD v2.1 (29 November 2026)  
**Purpose:** Define the containerization strategy for local development, automated testing, repeatable builds, and deployment support without changing the approved VendorSaathi product architecture.

---

## 1. Document authority and decision labels

### 1.1 Source of truth

The VendorSaathi PRD is the product source of truth. This document defines the container and Docker workflow needed to build and operate the approved system.

The supplied PRD contains a version-label discrepancy: the cover identifies v2.1, while document-control/footer material includes v2.0. Its body states that v2.1 supersedes v1.0 and v2.0. This document follows the v2.1 requirements.

### 1.2 Decision labels

- **Confirmed:** explicitly stated in the PRD or confirmed by the project owner.
- **Engineering recommendation:** a technical implementation recommendation, not an owner-approved product decision.
- **TBD / owner decision:** requires an explicit decision before the relevant release.
- **Verify:** depends on the current repository, provider plan, or deployment account and must be checked.

Do not silently treat a recommendation as an approved requirement.

### 1.3 Docker's role in VendorSaathi

Docker is a development and deployment-support tool. It does not change the product's logical architecture.

**Confirmed technology baseline:**
- Go backend API.
- PostgreSQL database hosted on Supabase for hosted environments.
- Supabase Storage for object/file storage.
- React + Vite Admin frontend.
- Two independent Flutter Android applications: Customer App and shared Vendor & Delivery Agent App.
- Go API hosted on Render.

Docker is useful for local PostgreSQL, reproducible backend builds, integration testing, and optional local service orchestration. Neither Flutter Android app is deployed as a Docker container to end users. The React frontend may be built in a container, but its hosting provider remains TBD.

---

## 2. Goals and non-goals

### 2.1 Goals

1. Make local backend development reproducible.
2. Provide a local PostgreSQL service for developers who do not want to use a shared Supabase development database.
3. Support clean database initialization and migration testing.
4. Build a small, reproducible Go API container when container deployment is selected.
5. Keep secrets out of images and source control.
6. Support CI builds and integration tests.
7. Provide health checks and predictable startup dependencies.
8. Make persistent local database data explicit and manageable.
9. Prevent demo seed/reset commands from targeting staging or production.
10. Keep local and hosted environment behaviour as consistent as practical.

### 2.2 Non-goals

Docker must not be used to:

- Replace Supabase as the confirmed hosted PostgreSQL provider.
- Replace Supabase Storage.
- Introduce an unapproved database technology.
- Introduce microservices solely to create more containers.
- Merge the two approved Flutter projects into one app or add a separate Agent app.
- Run Flutter Android builds inside production containers.
- Store production secrets in Docker images.
- Treat local container data as a production backup.
- Expose PostgreSQL publicly for convenience.
- Replace the existing landing page or its build system.
- Force the Admin frontend into a container if the selected static hosting provider does not need one.

### 2.3 Recommended starting point

**Engineering recommendation:** use Docker Compose for local PostgreSQL and optional local API orchestration. Keep the Go backend as a modular monolith unless project requirements justify another topology.

Do not add Redis, Kafka, RabbitMQ, MinIO, or another infrastructure dependency merely because Docker makes it easy to run. Add a dependency only when a documented requirement and implementation need exist.

---

## 3. Containerization architecture

### 3.1 Local development topology

```text
Developer machine
|
+-- Flutter Android apps: Customer App and shared Vendor & Delivery Agent App (run on host / emulator)
|
+-- React + Vite Admin frontend (runs on host)
|
+-- Docker Compose
    |
    +-- PostgreSQL container
    |     |
    |     +-- Named persistent development volume
    |
    +-- Optional Go API container
          |
          +-- PostgreSQL over Compose network
          +-- Supabase / external provider APIs as configured
```

The local API can also run directly on the developer machine. Both modes must use the same application configuration contract.

### 3.2 Hosted topology

```text
Flutter Android clients                 Browser
          |                                |
          +--------------- HTTPS ---------+
                          |
                          v
                    Go API on Render
                          |
             +------------+------------+
             |            |            |
             v            v            v
       Supabase DB   Supabase Storage  External APIs
                                      Razorpay
                                      OSRM
                                      OpenWeather
                                      Groq
                                      Google OAuth
```

The production database is Supabase PostgreSQL, not a PostgreSQL container hosted alongside the Render API.

### 3.3 Container boundaries

Recommended containers for local development:

| Container | Required? | Purpose |
|---|---:|---|
| PostgreSQL | Yes, if using local DB | Local relational database |
| Go API | Optional | Run API in a container for parity/testing |
| Migration runner | One-shot task | Apply migrations in a controlled way |
| Test runner | CI/local optional | Execute tests in a reproducible environment |

Do not create a permanent container for each Go module. Go modules remain packages inside the backend application unless a later architecture decision explicitly changes that.

---

## 4. Repository inspection before Docker changes

Before writing or changing Docker files, inspect the repository.

Required inspection:

- `go.mod` and Go toolchain version.
- API entry point and build command.
- Migration runner entry point and migration file directory.
- Configuration loader and required environment variables.
- Existing Dockerfile(s).
- Existing `.dockerignore`.
- Existing Compose files and service names.
- Existing health/readiness endpoints.
- Existing scripts and Makefile targets.
- Existing CI workflows.
- Existing frontend package manager and lockfile.
- Existing Flutter directories and Android build setup for both apps.
- Existing landing page under `development/landing/`.
- Existing asset directory `product_images/`.

Rules:

1. Reuse working Docker configuration where possible.
2. Do not overwrite a working Compose setup without understanding it.
3. Do not duplicate migration logic.
4. Do not add a second PostgreSQL service if one already exists and is correct.
5. Do not assume the repository uses `cmd/api` or `cmd/migrate`; inspect actual paths.
6. Do not include the `development/landing/` landing page or `product_images/` in the backend image unless a documented backend runtime need exists.
7. Do not include `.env` files, signing keys, database dumps, or local uploads in the build context.

---

## 5. Docker prerequisites and local setup

### 5.1 Required tooling

Recommended local prerequisites:

- Docker Engine.
- Docker Compose plugin (`docker compose`).
- Git.
- Go toolchain for native development and debugging.
- Flutter SDK and Android SDK for mobile development.
- Node.js and the repository's package manager for Admin frontend development.

Verify:

```bash
docker --version
docker compose version
docker info
```

On Linux, the developer must have permission to access the Docker daemon. Follow the operating system's supported Docker installation and permission guidance. Membership in the `docker` group grants highly privileged access to the host; treat it as equivalent to administrator-level access.

### 5.2 Start Docker

On a systemd Linux distribution, the service may be managed with:

```bash
sudo systemctl enable --now docker.service
```

The exact service name and installation method depend on the operating system and package source.

If Docker is unavailable:

1. Check whether the daemon is running.
2. Check the current user's permission to access the Docker socket.
3. Check kernel/package compatibility.
4. Inspect `systemctl status docker.service`.
5. Inspect `journalctl -u docker.service`.
6. Do not repeatedly change kernel modules or firewall configuration without identifying the actual error.

### 5.3 Verify Compose

```bash
docker compose version
docker compose config
```

`docker compose config` should parse the file and resolve the expected variables. It may warn about obsolete Compose attributes; follow the current Compose specification and remove obsolete fields when editing the file, without changing service behaviour unintentionally.

---

## 6. Local PostgreSQL Compose configuration

### 6.1 Purpose

A local PostgreSQL container is intended for development and automated tests. It must not be mistaken for the hosted Supabase database.

### 6.2 Example Compose file

The following is a reference implementation. Adapt it to the existing repository and its environment variable names.

```yaml
services:
  postgres:
    image: postgres:16-alpine
    container_name: vendorsaathi-postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-vendorsaathi}
      POSTGRES_USER: ${POSTGRES_USER:-vendorsaathi}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?Set POSTGRES_PASSWORD in your local environment}
    ports:
      - "${POSTGRES_HOST_PORT:-5433}:5432"
    volumes:
      - vendorsaathi_postgres_data:/var/lib/postgresql/data
    healthcheck:
      test:
        - CMD-SHELL
        - pg_isready -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"
      interval: 5s
      timeout: 3s
      retries: 20
      start_period: 5s
    networks:
      - vendorsaathi-local

volumes:
  vendorsaathi_postgres_data:

networks:
  vendorsaathi-local:
    driver: bridge
```

### 6.3 Configuration notes

- Pin a supported PostgreSQL major version. The example uses PostgreSQL 16; verify compatibility with the Supabase production version and the project's SQL features before changing it.
- Prefer a named volume for persistent local development data.
- Use a local-only password.
- Do not publish the database port on a public interface.
- The example binds the host port to the Docker host's default interface. If remote access is not needed, bind explicitly to loopback, for example `127.0.0.1:${POSTGRES_HOST_PORT:-5433}:5432`.
- Port `5433` is only an example host port. Select another available port if required.
- Container-to-container connections use the Compose service hostname `postgres` and container port `5432`.
- A process running directly on the developer machine uses the mapped host port.
- Do not use `localhost:5433` from inside the Go API container; use `postgres:5432`.

### 6.4 Start and inspect

```bash
docker compose up -d postgres
docker compose ps
docker compose logs -f postgres
```

Wait for the health check to report healthy before running migrations.

### 6.5 Connect from the host

Example connection pattern:

```text
postgresql://vendorsaathi:LOCAL_PASSWORD@127.0.0.1:5433/vendorsaathi?sslmode=disable
```

This is a local development connection example. Hosted Supabase connections require the appropriate TLS/SSL settings and provider-issued connection details.

### 6.6 Connect from another Compose service

Use:

```text
postgresql://vendorsaathi:LOCAL_PASSWORD@postgres:5432/vendorsaathi?sslmode=disable
```

The service name is the network hostname. The host-mapped port is not used for container-to-container traffic.

---

## 7. Persistent data and volume management

### 7.1 Named volume

The named PostgreSQL volume preserves database files across container replacement.

Commands:

```bash
docker volume ls
docker volume inspect vendorsaathi_vendorsaathi_postgres_data
```

The actual volume name may be prefixed by the Compose project name. Inspect rather than assume the final name.

### 7.2 Stop without deleting data

```bash
docker compose stop postgres
```

or:

```bash
docker compose down
```

`docker compose down` removes containers and the Compose network but normally preserves named volumes.

### 7.3 Destructive reset

```bash
docker compose down -v
```

<badge color="danger">Destructive</badge>

This removes Compose-managed named volumes and therefore deletes local PostgreSQL data in those volumes. Use only when the developer explicitly intends to destroy the local database.

Before executing:

1. Confirm the target Compose project.
2. Confirm the database is local and disposable.
3. Confirm no important local data needs to be retained.
4. Never run this against a production database or a shared environment.
5. Do not automate this command as part of ordinary startup.

### 7.4 Local backup

For useful local development data, create a logical dump using PostgreSQL tools compatible with the database version.

Example:

```bash
pg_dump \
  --host 127.0.0.1 \
  --port 5433 \
  --username vendorsaathi \
  --format custom \
  --file vendorsaathi-local.dump \
  vendorsaathi
```

The password should be supplied securely through a local prompt or protected environment mechanism, not written directly into shell history.

Restore only into an explicitly selected disposable database:

```bash
pg_restore \
  --host 127.0.0.1 \
  --port 5433 \
  --username vendorsaathi \
  --dbname vendorsaathi_restore_test \
  --clean \
  --if-exists \
  vendorsaathi-local.dump
```

Validate the dump and restore process. A local Docker volume is not a backup.

---

## 8. Go API Docker image

### 8.1 Requirements

The Go API image must:

- Build from the repository's actual Go module.
- Use a pinned or controlled Go toolchain version.
- Use `go.mod` and `go.sum`.
- Compile a Linux executable for the target runtime.
- Avoid including source-control history and local secret files.
- Avoid embedding `.env` files.
- Run as a non-root user where practical.
- Expose only the application port needed by the service.
- Honour the runtime `PORT` environment variable.
- Stop gracefully on termination.
- Include only the runtime dependencies required by the binary.
- Avoid writing durable business data to the container filesystem.
- Emit logs to standard output/error.
- Support health/readiness checks through the application.

### 8.2 Multi-stage Dockerfile example

This example assumes the API entry point is `./cmd/api` and the output binary can run without extra runtime libraries. Verify both assumptions before using it.

```dockerfile
# syntax=docker/dockerfile:1

FROM golang:1.XX-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /out/vendorsaathi-api \
      ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder /out/vendorsaathi-api /vendorsaathi-api
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/vendorsaathi-api"]
```

`1.XX` is an intentional placeholder. Replace it with the Go version required by the repository. Do not commit the placeholder.

If the API requires timezone data, templates, static files, migration files, or shared libraries at runtime, explicitly copy and configure those assets. Do not assume a static binary can run without them.

For ARM-based deployment targets, set the correct `GOARCH` or use BuildKit's target platform variables. Do not hardcode `amd64` if the selected runtime requires another architecture.

### 8.3 Alternative runtime base

If the API needs shell tools, dynamic libraries, or runtime packages, use a minimal maintained runtime image that includes only those dependencies. Document why the dependency is required and keep the image patched.

Do not use a full Go SDK image as the production runtime merely for convenience.

### 8.4 Build the image

```bash
docker build \
  --tag vendorsaathi-api:local \
  .
```

Run with a local environment file only if that file is ignored by Git and protected on disk:

```bash
docker run --rm \
  --env-file .env.local \
  -p 8080:8080 \
  vendorsaathi-api:local
```

The application must read its port from `PORT`. Set `PORT=8080` in this local example if the config loader requires it.

### 8.5 Build context hygiene

Use `.dockerignore` to exclude unnecessary and sensitive files. Example:

```dockerignore
.git
.gitignore

.env
.env.*
!.env.example

*.dump
*.sql.gz
*.log

coverage/
tmp/
bin/
dist/
build/

node_modules/
.dart_tool/
.flutter-plugins
.flutter-plugins-dependencies
.packages

android/.gradle/
android/app/build/

product_images/
development/landing/

*.jks
*.keystore
*.pem
*.key
service-account*.json
```

Adapt the ignore list carefully. If the Go API legitimately requires a file from a listed directory, copy only the necessary approved asset through an explicit build step rather than including the entire directory.

Do not exclude source files or migrations that the image genuinely needs.

### 8.6 Image metadata and provenance

**Engineering recommendation:** label images with:

- Product/service name.
- Git commit SHA.
- Build timestamp.
- Source repository.
- Release version.

Do not place secret values in labels or build metadata.

---

## 9. Optional Compose stack for API and database

### 9.1 When to use it

Use an API container in Compose when the team wants to test container startup, network configuration, or a production-like local API environment.

Developers may continue to run the Go API natively while using only the PostgreSQL container. Do not force both modes.

### 9.2 Example Compose extension

This is illustrative and must be adapted to the actual Dockerfile, config names, and migration command.

```yaml
services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-vendorsaathi}
      POSTGRES_USER: ${POSTGRES_USER:-vendorsaathi}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?Set POSTGRES_PASSWORD}
    ports:
      - "127.0.0.1:${POSTGRES_HOST_PORT:-5433}:5432"
    volumes:
      - vendorsaathi_postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB"]
      interval: 5s
      timeout: 3s
      retries: 20

  api:
    build:
      context: .
      dockerfile: Dockerfile
    restart: unless-stopped
    environment:
      APP_ENV: local
      PORT: 8080
      DATABASE_URL: ${DATABASE_URL:?Set DATABASE_URL for the API container}
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy

volumes:
  vendorsaathi_postgres_data:
```

If the API uses the Compose PostgreSQL container, `DATABASE_URL` must point to `postgres:5432`, not the host-mapped port. If it uses Supabase, it must point to the isolated development Supabase database instead. Choose one intentionally.

### 9.3 Migrations must remain a separate controlled step

Do not make every API replica automatically run schema migrations at startup.

Use a one-shot migration command or explicit release job. For example, if the migration runner is a separate Go command, build/run that command once against the selected database.

A Compose `depends_on` health condition only helps with container startup order; it does not replace migration validation or database readiness handling in the application.

### 9.4 Compose profiles

Profiles may be used to keep optional services out of the default startup. Do not add profiles for services that do not exist or are not needed.

---

## 10. Migration runner container and release jobs

### 10.1 Existing migration implementation

The project has an existing Go migration-runner implementation in its prior project context. OpenCode must inspect the current repository and reuse it if present and correct.

Do not create a second migration framework or duplicate migration metadata.

### 10.2 One-shot execution

A migration command should:

1. Read the target environment configuration.
2. Validate the database identity and environment.
3. Acquire the migration lock or otherwise ensure one runner.
4. Read ordered migration files.
5. Apply only unapplied migrations.
6. Record each successful migration.
7. Stop immediately on an unsafe or failed migration.
8. Return a non-zero exit status on failure.
9. Release locks and close database connections.
10. Print a sanitized summary.

### 10.3 Production safety

- Production migrations run as an explicit release step.
- Do not run destructive migration commands from the normal API startup path.
- Do not include production database credentials in the image.
- Inject credentials only into the migration job at execution time.
- Back up according to the deployment runbook before high-risk changes.
- Review SQL and expected lock duration.
- Use expand-and-contract migrations for compatibility across API versions.
- Test both clean install and upgrade from the previous schema.

### 10.4 Migration image reuse

If the API image contains the migration binary and required SQL files, it may be reused for a one-shot migration command. Alternatively, build a dedicated migration target from the same source revision.

Whichever approach is selected, ensure API and migration artifacts come from the same release commit.

---

## 11. Demo data in containers

### 11.1 Demo data source

Demo business records must be stored in PostgreSQL and loaded through the approved seed tooling. The frontend must not use hardcoded arrays as the source of demo products, users, orders, charts, or business statistics.

See `DEMO_DATA.md` for the complete dataset specification.

### 11.2 Safe demo seeding

The seed process must:

- Be idempotent.
- Use synthetic records.
- Run only when `APP_ENV=demo`.
- Require explicit seed/reset enablement.
- Verify the target database identity.
- Refuse staging and production.
- Identify records created by the demo seed process.
- Avoid deleting unrelated records.
- Provide a verification-only mode.
- Report results without printing passwords or secrets.

### 11.3 Container command safety

If a seed command is executed through Docker Compose:

- Require an explicit profile or command invocation.
- Do not run it automatically on ordinary `docker compose up`.
- Validate `APP_ENV` inside the seed executable.
- Validate database identity inside the seed executable.
- Do not rely only on a Compose profile or environment variable for safety.
- Do not mount a production secret file into a local container.

### 11.4 Example

The exact command depends on the repository. A safe conceptual pattern is:

```bash
APP_ENV=demo \
DEMO_SEED_ENABLED=true \
go run ./cmd/seed verify
```

A destructive reset must be a separate, explicit operation with additional confirmation and environment/database checks. Do not implement a generic `reset` command that can target any configured database.

---

## 12. Flutter and Android containerization

### 12.1 Runtime model

The two Flutter Android apps are each built and distributed as Android artifacts. Neither runs as a Docker service on a user's device.

### 12.2 Local development

Run the relevant Flutter project on the host machine or an Android development environment, repeating the checks for the Customer app and the shared Vendor & Delivery Agent app:

```bash
flutter pub get
flutter analyze
flutter test
flutter run
```

Docker may be used in CI to standardize parts of a build toolchain, but Android SDK, emulator, signing, and host-device access need deliberate setup.

### 12.3 CI container decision

**Engineering recommendation:** begin with a CI runner that already supports the required Android SDK and Flutter toolchain. Only introduce a custom Flutter build image if reproducibility or build-time requirements justify maintaining it.

If a custom image is used:

- Pin Flutter version/channel.
- Pin Android command-line tools and SDK packages.
- Accept Android licenses in the controlled build setup.
- Do not bake signing keys or passwords into the image.
- Inject each app's signing materials securely at release time.
- Avoid caching private signing files.
- Record toolchain versions with the build artifact.

### 12.4 Mobile secrets

No Docker image or Flutter build should contain:

- Groq API key.
- Razorpay secret key.
- Supabase service-role key.
- Database password.
- Google OAuth client secret.
- Server token-signing secret.

The Go backend owns privileged provider credentials.

---

## 13. React/Vite frontend containerization

### 13.1 Default deployment model

The Admin/landing-page hosting provider is TBD. A static frontend host may serve the Vite build directly without a long-running frontend container.

Do not create a frontend container unless the chosen host or local workflow requires it.

### 13.2 Optional static build image

If a container is needed for build reproducibility, use a multi-stage build:

```dockerfile
FROM node:XX-alpine AS builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM nginx:stable-alpine

COPY --from=builder /app/dist /usr/share/nginx/html
```

`XX` is a placeholder. Use the Node version compatible with the repository. Verify the build output directory and frontend routing requirements before using this example.

The final server configuration must support SPA route fallback and must not route API requests to the frontend index page.

### 13.3 Public configuration

Vite build variables are compiled into client-side assets. Only public values may be included.

Never pass backend secrets as `VITE_*` build arguments or environment variables.

### 13.4 Landing page preservation

The existing landing page under `development/landing/` must be inspected and preserved. Do not replace it with the sample Nginx setup or create a new frontend project just to satisfy containerization.

If the landing page and Admin Dashboard are separate build targets, document each build and deployment path without duplicating or losing the current site.

---

## 14. Networking

### 14.1 Compose network

Use a private Compose network for local service-to-service communication.

- PostgreSQL should not be reachable from the public internet.
- Only publish the ports needed by the developer host.
- API-to-database communication should use service DNS names.
- Do not publish internal-only ports without a clear need.

### 14.2 Host versus container addressing

| Caller | PostgreSQL host | PostgreSQL port |
|---|---|---:|
| Go API running on host | `127.0.0.1` | Mapped host port, e.g. `5433` |
| Go API in Compose | `postgres` | `5432` |
| Admin frontend in browser | API's configured HTTPS/local origin | API port |
| Flutter Android emulator | Host bridge/reachable host address | Published API port |
| Flutter physical device | Reachable development machine/LAN/tunnel address | Published API port |

Do not use `localhost` as a universal address across host, container, emulator, and physical device contexts.

### 14.3 Port conflicts

Before selecting a host port:

```bash
ss -ltnp
```

or use an equivalent operating-system tool to identify listeners.

If the host already runs PostgreSQL on `5432`, map the container to another available host port. Do not stop or uninstall the host database without understanding which applications depend on it.

### 14.4 External network access

The API container may need outbound HTTPS access to Supabase, Razorpay, OSRM, OpenWeather, Groq, and Google OAuth endpoints.

- Use TLS.
- Apply request timeouts.
- Apply bounded retries.
- Do not embed provider credentials in image layers.
- Do not assume container DNS or outbound networking is always healthy.
- Handle provider failures using the integration specifications.

---

## 15. Health checks and startup ordering

### 15.1 PostgreSQL health

Use `pg_isready` to verify the database accepts connections. This does not prove that all migrations have been applied or that the application schema is valid.

### 15.2 API health

The Go API should expose application health/readiness endpoints consistent with `DEPLOYMENT.md`.

Container health checks may call a lightweight endpoint if the runtime image includes a suitable HTTP client. Do not add an entire shell/tool package only for a superficial health check without evaluating the trade-off.

### 15.3 Startup sequence

Recommended local sequence:

1. Start PostgreSQL.
2. Wait for database health.
3. Run migrations as a separate controlled command.
4. Start the API.
5. Start frontend development server.
6. Start the relevant Flutter app on the emulator/device.
7. Run smoke tests.

The API must still handle a database temporarily becoming unavailable after startup. Compose startup ordering is not a substitute for runtime resilience.

---

## 16. Security requirements for Docker

### 16.1 Secrets

Never put secrets in:

- Dockerfile `ENV` instructions.
- Dockerfile `ARG` values that become part of image history.
- Image labels.
- Committed Compose files.
- Build logs.
- Container command-line arguments where visible to other local users.
- Frontend bundles.
- Container image layers.

Use local ignored environment files for development and the host's supported secret/environment configuration for hosted deployment.

### 16.2 Runtime user

- Run the API as a non-root user where practical.
- Avoid privileged containers.
- Do not mount the Docker socket into application containers.
- Do not use host networking unless specifically justified.
- Drop unnecessary Linux capabilities where supported.
- Use read-only root filesystems where compatible.
- Use a writable temporary directory only if required.
- Do not mount the developer's home directory into the API container.

### 16.3 Image hygiene

- Use maintained base images.
- Pin major/minor versions or digests where the release process supports it.
- Rebuild regularly to receive security updates.
- Scan images for known vulnerabilities.
- Keep the runtime image minimal.
- Avoid installing debugging tools in production images.
- Remove package-manager caches from build layers where appropriate.
- Do not copy `.git`, local secrets, test dumps, or private keys into images.

### 16.4 File uploads

Do not use a container's writable filesystem as permanent storage for user uploads.

- Use Supabase Storage.
- Persist object keys in PostgreSQL.
- Validate uploaded content in the backend.
- Keep private documents private.
- Treat container filesystem contents as ephemeral.

### 16.5 Logs

- Write logs to stdout/stderr.
- Let the hosting platform collect logs.
- Avoid logging credentials, tokens, private documents, raw audio, or sensitive assistant content.
- Use correlation IDs and sanitized error categories.

---

## 17. Resource limits and performance

### 17.1 Local development

Set local resource limits only where needed. Avoid starving PostgreSQL or the Go compiler on developer machines.

### 17.2 Hosted containers

If Render runs the Go API as a Docker-based service:

- Select an instance size based on measured CPU and memory use.
- Confirm the plan's resource and restart behaviour.
- Configure connection pools to remain within Supabase limits.
- Avoid assuming local Docker performance predicts hosted performance.
- Monitor memory, CPU, request latency, and restarts.
- Avoid unbounded goroutines, buffers, or request concurrency.

### 17.3 PostgreSQL

The hosted Supabase database is managed by Supabase. Do not apply Docker resource-limit instructions to the hosted database container; it is not managed by the project's Compose stack.

---

## 18. CI Docker workflow

### 18.1 Backend image validation

CI should:

1. Check out the exact commit.
2. Set up the required Docker BuildKit/buildx environment.
3. Build the API image.
4. Run unit/static checks.
5. Run migration tests against a disposable PostgreSQL service.
6. Run API integration tests.
7. Scan the image and dependencies.
8. Confirm no secret files or values were included.
9. Publish an image only through an approved registry and release process.

### 18.2 PostgreSQL integration service

Use a disposable PostgreSQL service/container for integration tests.

- Use synthetic test credentials.
- Use a unique database per job or isolated job execution.
- Apply migrations from a clean schema.
- Run tests.
- Collect logs on failure.
- Destroy the test database/container after the job.
- Never connect CI to production.

### 18.3 Image tagging

Recommended tags:

- Immutable commit SHA tag.
- Release version tag.
- Optional environment-specific deployment reference.

Do not rely only on mutable `latest` tags for production deployment. Record the exact image digest deployed.

### 18.4 Supply-chain checks

Recommended checks:

- Dependency vulnerability scan.
- Base-image vulnerability scan.
- Secret scan.
- Image provenance/build metadata.
- License review where required.
- Reproducibility check for critical release artifacts.

Choose tools compatible with the repository and CI provider; this document does not mandate a specific scanner.

---

## 19. Render deployment and Docker

### 19.1 Deployment choice

Render may build/deploy the Go service from source or from a Dockerfile, depending on the selected service configuration.

**TBD:** confirm the actual Render service mode and current repository deployment configuration.

### 19.2 If using a Dockerfile

- Ensure the Dockerfile builds the correct Go API entry point.
- Ensure the process reads `PORT`.
- Ensure it binds to the expected interface.
- Ensure the runtime user is non-root where practical.
- Ensure TLS root certificates are available for outbound HTTPS.
- Ensure graceful shutdown works.
- Inject environment variables through Render configuration.
- Do not include production `.env` files.
- Do not rely on local container volumes for persistent data.
- Use Supabase for PostgreSQL and Storage.
- Run migrations through a controlled release step.

### 19.3 If using native Go build

A native Render Go build may be simpler and is acceptable if it is reliable and reproducible. Do not introduce Docker merely for appearance.

### 19.4 Scaling

Before scaling to multiple API instances:

- Ensure all shared business state is in PostgreSQL or another approved shared service.
- Ensure timers are durable and concurrency-safe.
- Ensure webhooks and mutations are idempotent.
- Ensure workers do not run duplicate jobs.
- Ensure connection pool totals remain within database limits.
- Ensure no feature depends on local container disk.

---

## 20. Troubleshooting

### 20.1 Docker daemon unavailable

Symptoms:
- Cannot connect to Docker daemon.
- Docker commands fail before reading Compose configuration.

Checks:

```bash
systemctl status docker.service
journalctl -u docker.service -n 100 --no-pager
docker info
```

Check service installation, daemon status, socket permissions, disk space, and operating-system compatibility. Do not make unrelated kernel or firewall changes without evidence.

### 20.2 Permission denied on Docker socket

- Confirm the daemon is running.
- Inspect socket ownership and permissions.
- Follow the distribution's supported user/group configuration.
- Re-login or refresh the user session after group membership changes.
- Understand that Docker group access is highly privileged.
- Do not solve this by making the Docker socket world-writable.

### 20.3 Port already allocated

- Inspect listeners.
- Choose a different host port.
- Update the local database URL for host-run processes.
- Keep the container's internal port at `5432`.
- Do not change every application's port unnecessarily.

### 20.4 PostgreSQL container exits

Inspect:

```bash
docker compose ps
docker compose logs postgres
docker inspect <container-name>
```

Check:
- Password/environment configuration.
- Volume ownership and permissions.
- Disk space.
- PostgreSQL data directory compatibility.
- Port conflicts.
- Health-check output.

Do not delete the volume as the first troubleshooting action.

### 20.5 Database is healthy but API cannot connect

Check:
- Whether the API runs on host or inside Compose.
- Whether the hostname is correct for that network.
- Whether the correct port is used.
- Whether the database name/user/password match.
- Whether SSL mode is appropriate for the target.
- Whether the API loaded the intended environment file.
- Whether the database is accepting connections.

### 20.6 Docker build fails

Check:
- Go version.
- Module path and entry point.
- `go.mod`/`go.sum` consistency.
- Build context and `.dockerignore`.
- Target CPU architecture.
- Required runtime assets.
- Network access to dependency registries.
- Whether a placeholder version such as `1.XX` remains in the Dockerfile.

### 20.7 API starts but health check fails

Check:
- `PORT` parsing.
- Listener address.
- Health endpoint path.
- Runtime certificate files.
- Startup configuration validation.
- Database readiness requirements.
- Health-check command availability in the runtime image.

### 20.8 Compose warns about obsolete fields

Review the current Compose specification and remove obsolete attributes carefully. Validate with:

```bash
docker compose config
```

Do not make unrelated service, volume, or network changes merely to silence a warning.

---

## 21. Docker command reference

### 21.1 Inspect

```bash
docker version
docker info
docker compose version
docker compose config
docker compose ps
docker compose logs -f
docker ps -a
docker images
docker volume ls
docker network ls
```

### 21.2 Start and stop

```bash
docker compose up -d postgres
docker compose up -d
docker compose stop
docker compose down
```

### 21.3 Logs

```bash
docker compose logs postgres
docker compose logs -f postgres
docker compose logs --tail=200 api
```

### 21.4 Execute a command in PostgreSQL

```bash
docker compose exec postgres \
  psql -U vendorsaathi -d vendorsaathi
```

Use the actual configured database/user values.

### 21.5 Rebuild API

```bash
docker compose build api
docker compose up -d api
```

Check the service name in the actual Compose file.

### 21.6 Remove unused resources

Use pruning commands carefully. Docker pruning can delete stopped containers, unused images, networks, and build cache.

Do not use broad prune commands on a machine that contains important work or data without reviewing what will be removed.

---

## 22. Required Docker-related repository files

Create or update only what the repository needs:

| File | Purpose |
|---|---|
| `Dockerfile` | Reproducible Go API image build |
| `.dockerignore` | Exclude secrets and irrelevant build context |
| `compose.yaml` or `docker-compose.yml` | Local service orchestration |
| `.env.example` | Placeholder configuration reference |
| `Makefile` or scripts | Optional repeatable developer commands |
| CI workflow | Container build and test automation |
| `docs/DOCKER.md` | This operational specification |

Do not create multiple competing Compose files without a clear reason. If separate local, test, or production configurations are necessary, name and document them clearly.

---

## 23. Suggested developer commands

**Engineering recommendation:** provide a small set of documented commands through a Makefile or scripts. Adapt command names to the repository and avoid wrapping destructive operations in ordinary commands.

Example:

```makefile
.PHONY: db-up db-down db-logs api-test api-build docker-build

db-up:
	docker compose up -d postgres

db-down:
	docker compose stop postgres

db-logs:
	docker compose logs -f postgres

api-test:
	go test ./...

api-build:
	go build ./cmd/api

docker-build:
	docker build -t vendorsaathi-api:local .
```

Do not add a `reset` target that deletes volumes by default. If a destructive local reset helper is added, name it explicitly, require confirmation, and validate the target environment.

---

## 24. Acceptance test plan

### 24.1 Local PostgreSQL

- [ ] Docker daemon is available.
- [ ] Compose configuration validates.
- [ ] PostgreSQL starts and becomes healthy.
- [ ] Host-run Go API can connect using the mapped host port.
- [ ] Container-run Go API can connect using the Compose service hostname.
- [ ] PostgreSQL data survives container recreation.
- [ ] Local database can be backed up and restored.
- [ ] Destructive volume removal is not part of normal startup.

### 24.2 Go API image

- [ ] Docker build succeeds from a clean checkout.
- [ ] Correct Go version is used.
- [ ] Correct API entry point is compiled.
- [ ] Image does not contain `.env` or secret files.
- [ ] Image does not contain private signing keys.
- [ ] API runs with a non-root user where practical.
- [ ] API honours `PORT`.
- [ ] API binds correctly.
- [ ] Health/readiness checks work.
- [ ] Graceful shutdown works.
- [ ] Logs go to stdout/stderr.
- [ ] No durable upload depends on the container filesystem.

### 24.3 Migrations and demo data

- [ ] Migration command can be run once independently of API startup.
- [ ] Migration runner detects already-applied migrations.
- [ ] Concurrent migration execution is prevented.
- [ ] Failed migrations return a non-zero status.
- [ ] Demo seed is idempotent.
- [ ] Demo reset refuses non-demo environments.
- [ ] Demo seed/reset is not triggered by ordinary Compose startup.

### 24.4 CI and deployment

- [ ] CI builds the image from the intended commit.
- [ ] Integration tests use disposable PostgreSQL.
- [ ] CI does not use production credentials.
- [ ] Image scan and secret scan run.
- [ ] Deployed image/version can be traced to a commit.
- [ ] Render service reads runtime environment variables securely.
- [ ] Hosted database remains Supabase PostgreSQL.
- [ ] Hosted object storage remains Supabase Storage.

---

## 25. OpenCode implementation instructions

When implementing Docker support:

1. Inspect the current repository and Docker setup before editing.
2. Reuse the existing PostgreSQL Compose service if it is valid.
3. Preserve the current migration runner and migration files.
4. Do not add Redis, Kafka, RabbitMQ, MinIO, or other services without a documented need.
5. Do not create separate containers for Go modules.
6. Keep the local PostgreSQL service clearly separate from Supabase hosted databases.
7. Use named volumes for local database persistence.
8. Keep database ports bound to loopback unless a documented development need requires otherwise.
9. Use a multi-stage Go build if a production API image is required.
10. Use the actual Go version and API entry point from the repository.
11. Create a `.dockerignore` that excludes secrets, private keys, local data, and irrelevant frontend/mobile directories.
12. Never copy `.env` or production credentials into an image.
13. Ensure the API honours Render's `PORT`.
14. Run migrations as a controlled one-shot task, not in every API container startup.
15. Ensure business timers remain durable and safe across restarts/multiple instances.
16. Keep demo seed/reset commands explicit, idempotent, and protected by environment/database checks.
17. Do not containerize Flutter runtime or force the Admin frontend into a container without a real need.
18. Preserve the existing landing page under `development/landing/`.
19. Do not treat `product_images/` as backend runtime storage; use Supabase Storage for deployed assets.
20. Run the acceptance tests in this document and report exact results.

### 25.1 Required implementation deliverables

- Verified local PostgreSQL Compose service.
- `.dockerignore`.
- Go API Dockerfile if container deployment/build is selected.
- Optional API Compose service for local testing.
- Documented migration command/job.
- Safe local volume and backup guidance.
- Demo seed/reset safeguards.
- CI image build and scan steps if CI publishes images.
- Updated developer setup instructions.
- No committed secrets or private keys.

---

## 26. Final acceptance criteria

Docker implementation is complete when:

1. Developers can start an isolated local PostgreSQL service with documented commands.
2. The database persists across normal container restarts.
3. The local database can be reset only through an explicit destructive operation.
4. The Go API can run natively and, if configured, as a container.
5. Container networking is correct for host-run and container-run API modes.
6. The Go image is reproducible and does not contain secrets.
7. The API honours the runtime port and shuts down gracefully.
8. Migrations run as a separate controlled task.
9. Demo seeding is not triggered automatically and cannot target production.
10. CI can build and test the image without production credentials.
11. The hosted architecture continues to use Render, Supabase PostgreSQL, and Supabase Storage as specified.
12. Both Flutter apps remain Android applications rather than runtime containers.
13. The existing landing page and supplied project assets are preserved.
14. All optional infrastructure additions have a documented need and approval.

**End of `DOCKER.md`.**
