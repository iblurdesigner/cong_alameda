# Feature: Security hardening from audit

## Objective

Fix the security findings from the read-only audit: privilege escalation in user management, weak JWT secret handling, recovery email leakage/reuse, stale authorization, login brute force, error detail leaks, upload validation, missing uploads/preview serving, and basic HTTP security headers.

## Problem

Audit found a critical escalation path (SUPERINTENDENTE can promote/create SUPER_ADMIN), a hardcoded default JWT secret, recovery tokens logged to stdout (and email never sent), reset tokens accepted as access tokens and reusable, deactivated/role-changed users keeping access up to token expiry, no login rate limiting, internal error details exposed, client-trusted upload MIME types, missing static serving for `/uploads` and `/public` preview, and no security headers in nginx.

## Scope (authorized)

Backend security fixes, tests, nginx security headers, docs/feature record. No builds.

## Resolved TDD Mode

- Mode: strict TDD (`openspec/config.yaml` `testing.strict_tdd: true`), runner `go test ./...` (backend, run from a local Windows copy because Go cannot RLock UNC) and Jest via WSL (frontend; no frontend source changes expected).
- RED observed before each implementation, then GREEN, then REFACTOR.

## Routing

- Direct inline fallback (subagent runtime returned ECONNREFUSED earlier in session). Route: delegated-direct intended, inline applied as fallback.

## Delivery Forecast

- Estimated authored changed lines: ~500 (including tests). Strategy `ask-on-risk`, work-unit commits on `dev`; PR split decision deferred to PR time.

## Tasks

- [x] **S1 — Prevent privilege escalation in user management** (commit `cd55d8a`)
  - `UserHandler` depends on a local interface seam for testability.
  - Create: non-`SUPER_ADMIN` cannot create a `SUPER_ADMIN` (403).
  - Update: only `SUPER_ADMIN` can change `rol`; non-`SUPER_ADMIN` cannot modify a `SUPER_ADMIN` target; nobody can deactivate themselves.
  - Delete: non-`SUPER_ADMIN` cannot delete a `SUPER_ADMIN`; nobody can delete themselves.
  - Tests: `user_handler_roles_test.go`.

- [x] **S2 — JWT secret validation** (commit `0058d53`)
  - `config`: no silent hardcoded secret in production. Empty/default secret fails fast unless `ENV=development`, where a random secret is generated with a warning.
  - Tests: `config_test.go`.

- [x] **S3 — Separate access and reset tokens** (commit `60dcdf5`)
  - Access tokens carry `purpose: "access"`; `ValidateToken` rejects tokens with any other purpose (reset tokens can no longer authenticate).
  - Update existing jwt reset test expectation.
  - Tests in `pkg/jwt`.

- [x] **S4 — Single-use reset tokens and inactive user rejection** (commit `3c41fd3`)
  - `ResetPassword` fetches the user; rejects inactive users and tokens issued before the user's last update (password reset updates `updated_at`, so the token cannot be reused).
  - Tests in `auth_handler_reset_test.go`.

- [x] **S5 — Database-backed authorization in auth middleware** (commit `d4ae7f3`)
  - `Authenticate` loads the user after JWT validation via a local interface; rejects missing/inactive users (401) and uses the current DB role for `user_rol` instead of the token claim.
  - Tests updated/extended in `middleware/auth_test.go`.

- [x] **S6 — Login rate limiting + password policy** (commit `6470591`)
  - Login returns 429 when rate limited (key `login:<email>`).
  - Minimum password length 8 on reset and user creation.
  - Tests.

- [x] **S7 — SMTP password recovery without production token logging** (commit `08810a4`)
  - `SMTPEmailService` sends the reset link using existing `EmailConfig`/SMTP; `main` picks SMTP when enabled, otherwise console logger that hides the token outside `development`.
  - Tests in `email_service_test.go`.

- [x] **S8 — Stop leaking internal error details** (commit `74675e0`)
  - `main` error handler returns generic message for non-Fiber errors (logs internally); territorio upload error returns generic message.
  - Tests: `cmd/server/main_test.go`.

- [x] **S9 — Upload content validation (magic bytes)** (commit `a8c5e11`)
  - Image upload validates actual content (jpeg/png/webp) not just the header; PDF upload validates `%PDF-` magic.
  - Tests: `upload_validation_test.go`.

- [x] **S10 — Serve uploads/public preview and add nginx security headers** (commit `9245087`)
  - `app.Static("/uploads", cfg.UploadDir)`; register `/public/territorios/:id/previsualizar`.
  - `frontend/nginx.conf`: `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, CSP, `server_tokens off`.

- [x] **S11 — Final verification and record**
  - Backend `go test ./...` (local copy): all packages pass except pre-existing `internal/repositories` notification tests (fail without local Postgres SASL auth; unrelated).
  - Frontend Jest: 13 suites / 168 tests pass.
  - nginx.conf: syntax not validated locally (no nginx available); changes limited to add_header/server_tokens.

## Acceptance Criteria

- All S1–S10 behaviors covered by tests or validation evidence; existing suites stay green (except pre-existing Postgres env failure in `internal/repositories`).
- No privilege escalation path from `SUPERINTENDENTE` to `SUPER_ADMIN`.
- Recovery tokens never logged in production builds, cannot be used as access tokens, and cannot be reused.
- `/uploads` and `/public/territorios/:id/previsualizar` reachable through the backend.

## Progress

- Feature document created before first source write.
- S1 `cd55d8a`, S2 `0058d53`, S3 `60dcdf5`, S4 `3c41fd3`, S5 `d4ae7f3`, S6 `6470591`, S7 `08810a4`, S8 `74675e0`, S9 `a8c5e11`, S10 `9245087`.
- All tasks verified with strict TDD (RED observed before each implementation).
- Engram mirror pending (Engram MCP degraded).

## Residual risk / follow-ups

- Tokens and role remain in `localStorage` (XSS-readable). Migrating to httpOnly cookies is a larger change, out of scope.
- `/uploads` is served publicly (matching existing nginx intent); consider restricting if photos/PDFs are sensitive.
- CSP uses `'unsafe-inline'` for styles (Angular runtime styles).

## Next Step

- Commit the ODD feature document (optional) or open PR / push decision by user.
