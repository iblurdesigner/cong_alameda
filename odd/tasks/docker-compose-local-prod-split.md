# Feature: Split Docker Compose for local dev and VPS production

## Objective

Make local `docker compose up -d db` and the full local stack work again, while keeping the GitHub Actions → GHCR → VPS production deploy working.

## Problem

Commit `5bf66c0` ("feat: deploy vps") replaced local `build:` blocks in `docker-compose.yml` with:

```yaml
image: ghcr.io/${{ github.repository }}/backend:${{ github.sha }}
```

`${{ ... }}` is GitHub Actions expression syntax, not Docker Compose interpolation. Compose fails to parse the whole file (`invalid interpolation format`) even when only the `db` service is requested, so nothing can start locally. The same literal placeholders would also break `docker compose pull` on the VPS, because nothing substitutes them there.

## Why

User cannot raise local containers (`docker compose up -d db` fails) and wants both local dev and VPS deploy to work.

## Scope (authorized)

- Restore local build-based services in `docker-compose.yml` (as before `5bf66c0`).
- Add `docker-compose.prod.yml` for the VPS using GHCR images referenced through environment variables (`IMAGE_REPO`, `IMAGE_TAG`).
- Update `.github/workflows/deploy.yml` so the deploy step pulls the prod compose file with those variables and keeps push-to-`main` deploy working.
- Update `DEPLOY_INSTRUCTIONS.md` for the prod compose usage.
- Do NOT run builds (project rule); `docker compose config` validation is allowed.

## Out of scope

- TLS/nginx changes, VPS provisioning, registry visibility changes, secrets rotation.
- Changing application code or tests.

## Resolved TDD Mode

- Mode: strict TDD for application code (per `openspec/config.yaml`), not applicable to YAML infra config.
- Verification for this task: `docker compose config -q` validation for both compose files (with env vars supplied for prod) + workflow YAML review.
- Source: `openspec/config.yaml`; no project test runner exercises compose files.

## Routing & Delegation

- Single small infra change across 3-4 files; implemented inline (no 4+ file exploration mapping needed; writer trigger considered but changes are mechanical config edits, not 2+ non-trivial code files).
- Route: direct inline.

## Delivery Forecast

- Estimated authored changed lines: < 120; `ask-on-risk`; single work-unit commit.

## Tasks

- [x] **D1 — Restore local build in `docker-compose.yml`**
  - backend/frontend use `build: context: ./backend|./frontend, dockerfile: Dockerfile` (exact pre-`5bf66c0` shape).
  - Verify `docker compose config -q` passes and `docker compose config --services` lists db/backend/frontend.

- [x] **D2 — Add `docker-compose.prod.yml`**
  - Same db/backend/frontend topology as current VPS setup.
  - backend image: `ghcr.io/${IMAGE_REPO}/backend:${IMAGE_TAG}`; frontend image: `ghcr.io/${IMAGE_REPO}/frontend:${IMAGE_TAG}`.
  - Require `IMAGE_REPO` and `IMAGE_TAG` (fail fast when missing).
  - Verify `docker compose -f docker-compose.prod.yml config -q` passes with env set, fails cleanly without them.

- [x] **D3 — Update deploy workflow + docs**
  - `.github/workflows/deploy.yml`: add workflow `permissions` (contents read, packages write) so GHCR push works; deploy SSH script does `git pull`, exports `IMAGE_REPO`/`IMAGE_TAG`, then `docker compose -f docker-compose.prod.yml pull` and `up -d`.
  - `DEPLOY_INSTRUCTIONS.md`: document prod compose and how image env vars are supplied.

- [x] **D4 — Validate and record evidence**
  - Run compose config validation for both files; record observed output honestly.
  - Work-unit commit on `dev`.

## Acceptance Criteria

- `docker compose up -d db` (and full local stack commands) parse and work from the restored local `docker-compose.yml`.
- VPS deploy uses `docker-compose.prod.yml` with GHCR images resolved from `IMAGE_REPO`/`IMAGE_TAG`; workflow passes them from `github.repository` and `github.sha`.
- No `${{ ... }}` placeholders remain inside any compose file.
- Docs reflect local vs prod compose usage.

## Progress

- Feature document created before first source write.
- Engram mirror pending (Engram MCP degraded).
- Work-unit commit: `34b5434` `fix(deploy): split local and VPS compose files and pass image envs`

## Evidence

- `docker compose -f docker-compose.yml config -q` → `LOCAL_OK`; services: `db`, `backend`, `frontend`.
- `IMAGE_REPO=iblurdesigner/cong_alameda IMAGE_TAG=abc123 docker compose -f docker-compose.prod.yml config -q` → `PROD_OK`; images:
  `ghcr.io/iblurdesigner/cong_alameda/backend:abc123`, `ghcr.io/iblurdesigner/cong_alameda/frontend:abc123`, `postgres:15-alpine`.
- Prod compose without env fails fast: `required variable IMAGE_REPO is missing a value: IMAGE_REPO is required (owner/repo)`.
- No leftover `${{` expression in `docker-compose.yml` or `docker-compose.prod.yml`.
- `.github/workflows/deploy.yml` parsed OK (`js-yaml`): jobs `test,deploy`.
- Additional fixes while keeping VPS deploy working: GHCR `permissions` (`contents: read`, `packages: write`), Node test version 18 → 22 (Angular 21 requires Node ^20.19 || ^22.12), docker build contexts `./backend` / `./frontend` (Dockerfiles expect their own directory), GHCR login on VPS before pull, `git pull` on VPS before compose.
- Removed obsolete `version` attribute from both compose files.

## Next Step

- User runs `docker compose up -d db` locally; on push to `main` the deploy job uses `docker-compose.prod.yml`. Repo on VPS must be updated (git pull) and the SSH `cd /path/to/cong_alameda` path should be verified against the real VPS path.
