# Feature: Role-Based Access Control Hardening

## Objective

Make role assignment work end-to-end and enforce least-privilege access on reads and navigation so every user only sees what their role allows.

## Problem

1. `UserService.Create` overwrites the requested role with `VISITANTE`, so roles cannot be assigned at creation.
2. Routes in `backend/cmd/server/main.go` reference `OBSERVADOR`, a role that does not exist in the DB enum, model, validation or UI.
3. All read endpoints (users directory, casas, visitas, grupos, territorios, semanas, asignaciones, programas, publicadores, etc.) are only protected by `Authenticate()` with no role check. A `VISITANTE` can read the full user directory (emails/phones) and all operational data.
4. Frontend routes only use `authGuard` (token presence); any role can navigate to `/usuarios`, `/publicadores`, etc. by URL. The menu exposes operational sections to every role.
5. `user_handler.Create` validation message omits `SUPER_ADMIN`.
6. `RequireRole` type-asserts `c.Locals("user_rol").(string)` without guard (panic risk if local missing/mis-typed).

## Why

User requested a security-expert fix so roles can be assigned and access is limited to what each role permits.

## Scope (authorized)

- Backend role assignment, route read authorization, dead-role cleanup, middleware hardening, handler-level own-visitas scoping for `VISITANTE`, tests.
- Frontend role route guard, role-based menu visibility, VISITANTE-safe visita list behavior, tests.
- No build after changes (user runs builds manually).

## Out of scope

- New `OBSERVADOR` role (would be a feature; dead references are removed instead).
- Changing existing write permissions (POST/PUT/DELETE role lists stay as-is).
- Audit logging, rate limiting, or token/session redesign.

## Constraints

- Layered pattern: model -> dto -> repo -> service -> handler -> route.
- Conventional commits; work-unit commits on `dev`.
- Do NOT run build (`go build` / `ng build`) after changes.

## Resolved TDD Mode

- Mode: **strict TDD active** (`testing.strict_tdd: true`, `apply.tdd: true`).
- Source: `openspec/config.yaml`.
- Runners: backend `cd backend && go test ./...`; frontend `cd frontend && npm test` (Jest 30 + jest-preset-angular).
- Required per task: observe RED first, then GREEN, then REFACTOR. Never invent evidence.

## Access Matrix (target)

Roles: `SUPER_ADMIN`, `SUPERINTENDENTE`, `ANCIANO`, `VISITANTE`.

| Area | Read | Write (unchanged) |
| --- | --- | --- |
| Users directory (`GET /users`, `/users/visitantes`, `/users/:id`) | SUPER_ADMIN, SUPERINTENDENTE, ANCIANO | SUPERINTENDENTE, SUPER_ADMIN |
| Casas (`GET /casas`, `/casas/sectores`, `/casas/:id`) | SUPER_ADMIN, SUPERINTENDENTE, ANCIANO | SUPERINTENDENTE, SUPER_ADMIN |
| Visitas (`GET /visitas`, `/visitas/:id`) | SUPER_ADMIN, SUPERINTENDENTE, ANCIANO: all; VISITANTE: own visitas only (filtered by visitante id) | SUPERINTENDENTE, SUPER_ADMIN |
| Visitas stats (`GET /visitas/stats`) | Any authenticated (aggregate counts only, no PII; needed by default dashboard) | - |
| Publicadores, grupos, territorios, semanas, dias, tipos-asignacion, asignaciones, programas-predicacion, programas-visita, programa-vym, publicadores-vym (GET) | SUPER_ADMIN, SUPERINTENDENTE, ANCIANO | unchanged |
| Notificaciones (`GET /notificaciones`, mark read) | Any authenticated (handler already scopes by own user id) | - |
| `/auth/me` | Any authenticated | - |

Frontend routes:
- All roles (authGuard only): `/dashboard`, `/perfil`, `/notificaciones`, `/visitas`.
- SUPER_ADMIN, SUPERINTENDENTE, ANCIANO: `/casas*`, `/grupos*`, `/territorios`, `/dia-predicacion`, `/predicacion-visita`, `/semanas/:id`, `/asignaciones*`, `/publicadores`.
- SUPER_ADMIN only: `/usuarios`.
- Menu: Dashboard, Perfil, Visitas, Notificaciones visible to all; operational sections only for SUPER_ADMIN/SUPERINTENDENTE/ANCIANO; Administración gating stays.

## Routing & Delegation

- Mapping: done inline during exploration (already read 4+ files across prior session work).
- Writers: delegated (`general` subagent), one writer at a time; backend then frontend.
- Triggers: writer trigger (2+ non-trivial files) — delegated.

## Delivery Forecast

- Estimated authored changed lines: ~350-400 across 2 work-unit commits.
- Strategy: `ask-on-risk` (default); within ~400-line budget, single PR slice expected.

## Tasks

- [x] **R1 — Backend: role assignment on create**
  - Strict TDD: add failing tests first, then fix.
  - `services/user_service.go`: remove unconditional `user.Rol = models.RolVisitante`; default to `VISITANTE` only when role is empty.
  - `handlers/user_handler.go`: Create validation message lists all 4 roles.
  - Tests: `services/user_service_test.go` (preserves provided role; defaults to VISITANTE when empty); handler test for role preserved through Create (mock repo/service as existing patterns allow).

- [x] **R2 — Backend: remove ghost `OBSERVADOR` role**
  - `cmd/server/main.go`: remove `"OBSERVADOR"` from programas-visita routes.
  - No other behavior change.

- [x] **R3 — Backend: read authorization + own-visitas scoping + middleware hardening**
  - Strict TDD: add failing tests first, then implement.
  - `middleware/auth.go`: safe role lookup (no panic on missing/mis-typed local; 403).
  - `handlers/visita_handler.go`: `List` and `GetByID` scope `VISITANTE` to own visitas (use existing `GetVisitasPorVisitante`; GetByID returns 403/404 for non-owned visita).
  - `cmd/server/main.go`: add `RequireRole` per Access Matrix to GET routes (users, casas, publicadores, grupos, territorios, semanas, dias? GET, tipos-asignacion, asignaciones, programas-predicacion, programas-visita, programa-vym, publicadores-vym). Visitas GET allow VISITANTE (handler scopes). Stats remain authenticated-only.
  - Tests: middleware role lookup malformed local; visita handler VISITANTE sees only own visitas / cannot GetByID another's visita.

- [x] **R4 — Frontend: role guard, route data, menu visibility, VISITANTE visita-list**
  - Strict TDD: add failing specs first, then implement.
  - New `core/guards/role.guard.ts` (data-driven allowed roles, redirect to `/dashboard`).
  - `app.routes.ts`: attach role data per matrix.
  - `app.component.ts`: hide operational menu items for VISITANTE.
  - `visita-list.component.ts`: skip `loadUsers()` for VISITANTE and hide visitor-assignment/edit controls for VISITANTE.
  - Tests: `role.guard.spec.ts`; adjust/extend existing specs if affected.

- [x] **R5 — Close: run checks and record evidence**
  - `cd backend && go test ./...`
  - `cd frontend && npm test`
  - Record actual results, any failure honestly.

## Acceptance Criteria

- Creating a user with an explicit role persists that role (all 4 valid roles); empty role defaults to `VISITANTE`.
- No route references a non-existent role.
- Unauthenticated -> 401; authenticated wrong role on protected reads -> 403; `VISITANTE` can only read own visitas and is blocked from directories and operational modules.
- Frontend navigation and menu match the matrix; guard redirects unauthorized roles.
- Backend and frontend test suites pass (or failures reported honestly).

## Progress

- Feature document created before first source write.
- Routing deviation: the delegated writer (`general` subagent) failed twice with runtime `ECONNREFUSED` (no repo changes); implemented inline as fallback.
- Pre-existing broken file `backend/internal/services/admin_hash_test.go` was 0 bytes on base and blocked `go test ./internal/services`; restored its package clause (commit `4a9c8e7`).

### Work-unit commits (branch `dev`)

| Task | Commit | Message |
| --- | --- | --- |
| fix | `4a9c8e7` | `fix(test): restore package clause in empty admin_hash_test.go` |
| R1 | `f951db6` | `fix(auth): preserve requested role when creating user` |
| R2 | `cbf8c52` | `fix(auth): remove nonexistent OBSERVADOR role from routes` |
| R3 | `2dff554` | `feat(auth): enforce role-based read authorization and own-visitas scoping` |
| R4 | `74c49ba` | `feat(auth): add role route guard and role-based menu visibility` |

### TDD evidence (strict TDD active)

- R1: RED observed (`Create(SUPER_ADMIN/SUPERINTENDENTE/ANCIANO): requested role was not preserved, got VISITANTE`) → fixed → GREEN (`ok cong-alameda-backend/internal/services`).
- R2: `OBSERVADOR` removed from `programas-visita` route role lists; grep across `backend/` returns no matches.
- R3: RED observed (middleware panic on missing/non-string `user_rol`; new handler scope tests failing) → implemented → GREEN (`ok internal/middleware`, `ok internal/handlers`).
- R4: RED observed (guard spec module not found; routes metadata undefined; menu showed operational sections to VISITANTE; visita-list called `getUsers` and showed edit controls for VISITANTE) → implemented → GREEN (4 suites, 15 tests).

### Final checks

- Backend: `go test ./...` (run on a local Windows copy of `backend/` because Go on Windows cannot RLock UNC paths).
  - Green: `internal/handlers`, `internal/middleware`, `internal/models`, `internal/services`, `pkg/jwt`.
  - Failing (pre-existing environment, not related to changes): `internal/repositories` — 5 notification repo tests fail to connect to `localhost:5432` because of Postgres SASL auth (`FATAL: password authentication failed for user "postgres"`).
- Frontend: Jest in WSL (fnm node v22.17.0): `Test Suites: 13 passed, 13 total`, `Tests: 168 passed, 168 total`.
- Builds were NOT run (project rule).
- Engram mirror pending: Engram MCP degraded (`gentle-engram could not resolve a safe project identity`).
- RDD mode read as `off (decided by clone_local)`; no review started (ordinary repo policy).
- Change size: 17 files, 1006 insertions / 159 deletions across the 4 work-unit commits (includes new tests) — exceeds the ~400-line review budget heuristic; split/chained PR or `size:exception` decision is pending for when a PR is opened.

## Next Step

- Review commits on `dev`; if a PR is opened, choose chained PR slices or maintainer-approved `size:exception`. Optionally re-sync the ODD document mirror to Engram once it is available.
