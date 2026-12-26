# Login Redesign & User Registration with SUPER_ADMIN Approval

Feature: Redesign the login screen to match the app's Calescence design system and add public user registration requiring explicit `SUPER_ADMIN` approval before the account can sign in.
Branch: `feat/login-redesign-user-approval` (from `main` at `1342dbb`).
TDD/Checks: Standard Go tests (`go test ./...`), Jest (`npm test -- ...`), lint (`npm run lint` in frontend). No `go build` / `ng build` per `AGENTS.md`.

## Specs

- **S1**: "Hay que mejorar el login con un mejor diseño."
  - Fix the mobile inline label/input bug shown on `/login`.
  - Match the app's Calescence Modern Minimalist design system (light/dark themes, `Plus Jakarta Sans` + `Inter`, Material Symbols Outlined, brand mark `hub` + `App Congregación Alameda`).
  - Fix undefined `--primary-hover` token (use `--primary-dark`).
  - Reposition `¿Olvidaste tu contraseña?` next to the password label, add password visibility toggle, input icons, and distinct styling for pending/rejected alerts vs invalid credentials.
- **S2**: "Y sobre todo añadir la opción de que se registre un usuario."
  - Public endpoint `POST /api/auth/register` (rate-limited, validates `nombre`, `email`, `password` >= 8 chars, optional `telefono`).
  - Public Angular route `/registro` linked from `/login`, matching the redesigned auth layout, with confirmation state explaining that approval is required before signing in.
- **S3**: "Pero el súper admin será quien lo apruebe el registro, una vez aprobado podrá usar la aplicación"
  - Migration `027_add_user_approval_status.sql` adds `estado_aprobacion VARCHAR(20) NOT NULL DEFAULT 'APROBADO'` with `CHECK (estado_aprobacion IN ('PENDIENTE', 'APROBADO', 'RECHAZADO'))` and index, keeping existing users `APROBADO`.
  - Self-registered users are always created with `rol = 'VISITANTE'`, `activo = false`, `estado_aprobacion = 'PENDIENTE'`.
  - `Login` checks password first so attackers cannot enumerate account state: wrong password returns uniform `401 invalid_credentials`; valid password on `PENDIENTE` returns `403 pending_approval`; valid password on `RECHAZADO` returns `403 account_rejected`; deactivated `APROBADO` user continues to return uniform `401 invalid_credentials`.
  - `POST /api/users/:id/approve` and `POST /api/users/:id/reject` are restricted to `SUPER_ADMIN` only. Approving sets `estado_aprobacion = 'APROBADO'`, `activo = true`, and optional validated `rol` (defaults to current role). Rejecting sets `estado_aprobacion = 'RECHAZADO'`, `activo = false`.
  - `PUT /api/users/:id` prevents non-`SUPER_ADMIN` callers from modifying or activating users whose `estado_aprobacion != 'APROBADO'`.
  - `GET /api/users` supports optional `?estado_aprobacion=` filter and returns `estado_aprobacion` on every `UserResponse`.
  - `/usuarios` (`SUPER_ADMIN`) adds filter tabs (`Todos`, `Pendientes` with count badge, `Aprobados`, `Rechazados`), approval status badges, and `Aprobar` (with role selector) / `Rechazar` actions on both desktop table and mobile cards.

## Tasks

- [x] **T1** (S3) — DB migration `027_add_user_approval_status.sql`, `models.User`, `dto`, and `UserRepository` support for `estado_aprobacion`. Checks: `go test ./internal/services/... ./internal/handlers/...` pass.
- [x] **T2** (S2, S3) — Backend `UserService`, `AuthHandler` (`Register`, `Login` status handling), `UserHandler` (`Approve`, `Reject`, `Update` guard, `List` filter), `main.go` routes, and unit tests. Checks: same Go test run.
- [x] **T3** (S1, S2) — Frontend `AuthService` (`register`), `auth.interceptor.ts`, `app.routes.ts`, redesigned `LoginComponent`, new `RegisterComponent`, and shared auth styles (`auth-layout.scss`). Checks: `app.routes` Jest spec pass.
- [x] **T4** (S3) — Frontend `UserService` (`estado_aprobacion`, `approveUser`, `rejectUser`) and `UsuariosListComponent` approval tabs, pending count badge, and approve/reject controls. Checks: manual; lint not run (per AGENTS.md no build).

## Log

- **L1**: "Hay que mejorar el login con un mejor diseño. Y sobre todo añadir la opción de que se registre un usuario. Pero el súper admin será quien lo apruebe el registro, una vez aprobado podrá usar la aplicación" (attached screenshot of mobile `/login` showing broken inline label+input layout and off-brand purple gradient).
