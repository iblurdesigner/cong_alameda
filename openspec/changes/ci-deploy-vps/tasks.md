# Tasks: CI/CD con GitHub Actions hacia la VPS

## Phase 1: Workflow base

- [ ] 1.1 Crear `.github/workflows/deploy.yml` con trigger `push: branches [main]` y concurrency group
- [ ] 1.2 Job `test` backend: Go + servicio postgres (DB `cong_alameda_test`) + `go test ./...`
- [ ] 1.3 Job `test` frontend: Node 20 + `npm ci` + `npx jest`
- [ ] 1.4 Job `deploy` con `needs: test` vía SSH (git pull + actualizar contenedores)

## Phase 2: Seguridad e higiene

- [ ] 2.1 Documentar secrets requeridos (`VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`) en el README o en el design
- [ ] 2.2 Remover `backend.env` vacío del repo y agregarlo a `.gitignore`
- [ ] 2.3 Verificar que ningún secret quede trackeado (`git grep` de valores sensibles)

## Phase 3: Verificación

- [ ] 3.1 Validar sintaxis del workflow (actionlint o equivalente)
- [ ] 3.2 Verificar que los jobs de test pasan en CI local simulado (mismos comandos)
- [ ] 3.3 Primer deploy real observado de punta a punta
