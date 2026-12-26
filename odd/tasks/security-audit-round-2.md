# Feature: Security hardening round 2 (Cloudflare-style source-first audit)

Two read-only security auditors (backend/infra and frontend) audited the codebase after commits `cd55d8a..9245087` following Cloudflare's source-first security audit methodology (reconnaissance -> coverage-led hunting -> candidate validation). This document tracks the unambiguous defensive fixes in round 2 and separates architectural/product decisions left for the user.

## Specs

- **S1**: Close passwordless public PostgreSQL access in `pg_hba.conf` (`0.0.0.0/0 trust` -> `scram-sha-256`, no `0.0.0.0/0`) and remove exposed `5499:5432` port and hardcoded `password123` in `docker-compose.prod.yml` (require env vars `${POSTGRES_PASSWORD:?}` and `${DATABASE_URL:?}`).
- **S2**: Prevent SMTP CRLF header injection in `email_service.go` and `notification_service.go` by rejecting `\r`/`\n` in header values and validating recipient emails with `net/mail.ParseAddress`.
- **S3**: Fix login lockout DoS and recovery rate-limit bypass (`rate_limiter.go`, `auth_handler.go`, `main.go`): do not lock out accounts on successful login, support per-IP/per-email failed attempt tracking with reset on success, normalize/prefix recovery keys, and avoid `403 user_inactive` enumeration on login.
- **S4**: Close backend medium/low findings: require operational/read roles on `/api/visitas/stats`, stop leaking `err.Error()` in 5 handlers, sanitize `Content-Disposition` in territory preview and remove unsafe `filepath.Glob` fallback, copy context before goroutine in `visita_handler.go`, set HTTP timeouts and `BodyLimit` in `main.go`, enforce minimum `JWT_SECRET` length outside dev, guard CORS `Allow-Credentials` against `*`, and normalize email lookup case in `user_repo.go`.
- **S5**: Close frontend/nginx low-risk findings: re-declare `Content-Security-Policy` and `Permissions-Policy` in `nginx.conf` static regex location, remove `underscores_in_headers on;`, restrict `authInterceptor` Bearer header to API origin/relative `/api`, fix `/auth/login` redirect to `/login` and exclude `/auth/` endpoints from 401 auto-logout, and align `recovery.component.ts` min password length to 8.
- **S6**: Verify with `go test ./...` (noting any pre-existing Postgres env failures) and document remaining user-decision items (`/uploads` & `/public` auth, Google Maps key/CSP, `localStorage` -> `HttpOnly` cookies, Dockerfile/Actions upgrades).

## Tasks

- [x] **T1** (S1) — Route: inline (config files, <40 lines). Commit: pending (`.git` is read-only in sandbox).
- [x] **T2** (S2) — Route: inline (2 services + unit tests). Commit: pending (`.git` is read-only in sandbox).
- [x] **T3** (S3) — Route: inline (rate limiter + auth handler + tests). Commit: pending (`.git` is read-only in sandbox).
- [x] **T4** (S4) — Route: inline (focused handler/config/middleware edits + tests). Commit: pending (`.git` is read-only in sandbox).
- [x] **T5** (S5) — Route: inline (`nginx.conf`, `auth.interceptor.ts`, `recovery.component.ts`). Commit: pending (`.git` is read-only in sandbox).
- [x] **T6** (S6) — Route: inline (test verification & closeout). `go test ./...` passes for `cmd/server`, `internal/config`, `internal/handlers`, `internal/middleware`, `internal/models`, `internal/services`, `pkg/jwt`; only pre-existing `internal/repositories` fails (no Postgres on `127.0.0.1:5432`). Frontend Jest and `nginx -t` unavailable in container (`node`/`npx`/`nginx` missing).

## TDD Mode

- Mode: strict TDD (`openspec/config.yaml` `testing.strict_tdd: true`). Backend runner: `go test ./...` (Go 1.22.10 Linux). Frontend: Jest unavailable in this container (no `node`/`npx`).

## Deferred / User Decisions

- `/uploads` and `/public/territorios/:id/previsualizar`: moving behind auth requires frontend blob/signed-URL changes.
- Hardcoded Google Maps API key in `frontend/src/index.html` and `programa-visita-list.component.ts`, plus matching CSP origins.
- Migrating JWT/role from `localStorage` to `HttpOnly; Secure; SameSite` cookies.
- Upgrading EOL `golang:1.21-alpine` / non-root `nginx-unprivileged` Dockerfiles and pinning GitHub Actions SHAs.

## Log

- **L1**: "puedes aumentar la seguridad. Hasta ahora tenemos esto: ... usa la Security Audit Skill de Cloudflare, Para instalarla, usa un comando como este: npx skills add https://github.com/cloudflare/security-audit-skill --skill security-audit --global" (Note: `node`/`npx` not available in this Linux environment; applied Cloudflare's source-first multi-phase audit methodology directly via parallel read-only subagents.)
- **L2**: "protejamos" — Replaced public `app.Static("/uploads", ...)` and `/public/territorios/:id/previsualizar` with authenticated `/uploads/*` (`newProtectedUploadHandler` with path-traversal protection + `Cache-Control: private, max-age=300` + `X-Content-Type-Options: nosniff`) and `/api/territorios/:id/previsualizar`; migrated frontend media/preview fetches to authenticated `HttpClient` blobs (`AuthMediaService`, `AuthImgPipe`, `TerritorioService.fetchPreviewBlob`), updated `authInterceptor` for `/uploads/`, and added `blob:` to `frame-src` in `frontend/nginx.conf`. Verified with `go test ./cmd/server/...` (`TestProtectedUploadHandler`: 5/5 pass).
- **L3**: "corrije todo" — Added `schema_migrations` tracking in `database/postgres.go` and removed `password = ...` resets from `007_add_superadmin_role.sql` and `000010_seed_admin_user.sql`; restricted `/uploads/territorios/*` to `readRoles` (excluding `VISITANTE`); added `filepath.EvalSymlinks` containment check in `newProtectedUploadHandler` (+ symlink test); configured Fiber `ProxyHeader` + `EnableTrustedProxyCheck` + `TrustedProxies` for Docker/local proxy ranges; capped `RateLimiter` maps at 10,000 entries; forced `.pdf` extension in `TerritorioService.Upload`; enforced 10MB file size limit in `CasaHandler.UploadFoto`; added `AuthMediaService.clear()` called from `AuthService.logout()` (and removed debug log); removed residual `location /public` and added explicit `Authorization` forwarding under `location ^~ /uploads` in `frontend/nginx.conf`. Verified: `go test ./cmd/server/...` (6/6 upload tests + 2/2 error handler tests) and `go test ./...` green except pre-existing `internal/repositories` Postgres env failure.
