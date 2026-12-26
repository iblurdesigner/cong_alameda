# Discursos Públicos

Feature to register incoming and outgoing public talks inside the Asignaciones section.

## Specs

- S1: "Dentro de la seccion ASIGNACIONES, quiero un apartado para registrar los discursos publicos de hermanos que vienen a la congregación como de los que salen."
- S2: "Para ello se va a visualizar: la fecha del discurso, el titulo de discurso y numero de bosquejo. Canción."

## Tasks

- [x] T1 (S1, S2) | route: inline | Backend migration, model, DTO, repository, service, handler, routes, and unit tests for `/api/discursos-publicos` | commit: uncommitted
- [x] T2 (S1, S2) | route: inline | Frontend service, `DiscursosPublicosComponent` (list, filter entrante/saliente, search, create/edit/delete modal), route, sidebar link, shortcut in `asignacion-list`, and Jest tests | commit: uncommitted
- [x] T3 (S1, S2) | route: inline | Run backend and frontend test suites and record verified results | commit: uncommitted

## Log

- L1: "Dentro de la seccion ASIGNACIONES, quiero un apartado para registrar los discursos publicos de hermanos que vienen a la congregación como de los que salen. Para ello se va a visualizar: la fecha del discurso, el titulo de discurso y numero de bosquejo. Canción."
- L2: Route: inline (single cohesive feature following existing `programa_vym`/`publicadores_vym` patterns). Risk: item 1 (adds new DB migration table `025_discursos_publicos.sql`, additive only — does not alter or delete existing data). Note: Engram `mem_current_project` failed due to `.git` hardlink permission in sandbox, so Engram mirror is skipped.
- L3: Note per AGENTS.md rule 4: do NOT run full build after changes; run focused unit tests instead.
- L4: Backend verified: `go test -v ./internal/services -run TestDiscursoPublico` (PASS, 0.502s), `go test -v ./internal/handlers -run TestDiscursoPublico` (PASS, 0.841s), `go vet` (exit 0).
- L5: Frontend verified: `npx jest src/app/features/asignaciones/discursos-publicos/discursos-publicos.component.spec.ts src/app/app.routes.spec.ts src/app/app.component.spec.ts --no-coverage` (3 suites passed, 10/10 tests passed).
