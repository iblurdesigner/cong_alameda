# Design: CI/CD con GitHub Actions hacia la VPS

## Contexto

- Repo en `github.com/iblurdesigner/cong_alameda`; flujo de ramas: trabajo en `dev`, releases merges a `main`.
- La VPS ya está desplegada: `git pull` + `docker compose up -d --build`, con `backend/.env` configurado a mano.
- Migraciones de DB corren automáticamente al arrancar el backend (`database.RunMigrations` en `main.go`) — el deploy no necesita paso de migración explícito.
- El nginx del frontend expone todo el stack en el puerto 80 (`/api`, `/uploads`, `/public` → backend:8080).

## Decisión de arquitectura: dónde se construyen las imágenes

**Opción A — Build en la VPS (simple):**
El job SSH ejecuta `git pull && docker compose up -d --build`.
- ✅ Cero configuración extra (sin registry, sin más secrets).
- ❌ El build del frontend es `npm install` + `ng build` **dentro de Docker**: un Angular build típico necesita 2-4 GB de RAM. En una VPS chica (≤2 GB) puede morir con OOM.

**Opción B — Build en CI + GHCR (robusto):**
Actions construye las imágenes `backend` y `frontend`, las pushea a GitHub Container Registry, y en la VPS solo hace `docker compose pull && up -d`.
- ✅ La VPS solo descarga imágenes ya listas: deploys rápidos y sin riesgo de OOM.
- ✅ La misma imagen que pasó los tests es la que corre en producción (build reproducible).
- ❌ Requiere `packages: write` y login a GHCR en el workflow; compose necesita referencias a las imágenes del registry.

**Recomendación:** Opción B si la VPS tiene ≤2 GB de RAM (lo más común); Opción A si tiene ≥4 GB. Se resuelve con una pregunta al usuario.

## Gating de tests

- `backend`: `go test ./...` con servicio `postgres:15` en Actions y DB `cong_alameda_test` creada en el healthcheck/init (los tests de `internal/repositories` usan `localhost:5432` con `postgres/postgres` y **fallan** —no skip— si la DB no responde).
- `frontend`: `npm ci && npx jest` (no necesita DB).
- El job `deploy` tiene `needs: test` — sin tests verdes no hay deploy.

## Seguridad

- Secrets en GitHub Secrets: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY` (clave privada dedicada, sin passphrase, solo autorizada para el usuario de deploy).
- Concurrency group para evitar deploys simultáneos superpuestos.
- `backend.env` (vacío y trackeado) se remueve del repo en este cambio.

## Rollback

`git revert` del commit malo + push a `main` re-ejecuta el pipeline. En la VPS queda el estado anterior en el historial de git.
