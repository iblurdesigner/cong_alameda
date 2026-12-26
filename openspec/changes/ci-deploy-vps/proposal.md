# Proposal: CI/CD con GitHub Actions hacia la VPS

## Intent

Automatizar el deploy de `cong_alameda` a la VPS: cada push a `main` debe ejecutar los tests del proyecto y, si pasan, actualizar la aplicación en el servidor de producción sin intervención manual.

## Scope

- **Incluido**: workflow de GitHub Actions (`.github/workflows/deploy.yml`), gating de tests (backend Go + frontend Jest), paso de actualización remota en la VPS vía SSH, documentación de los secrets requeridos.
- **Fuera de alcance**: TLS/certificados (lo maneja el usuario en la VPS), cambios en el código de la aplicación, ramas de feature (el deploy solo se dispara desde `main`).

## Approach

1. Job `test`: backend con servicio PostgreSQL en Actions (los tests de repositorio usan `postgres://postgres:postgres@localhost:5432/cong_alameda_test`) + frontend con Jest.
2. Job `deploy`: solo si `test` pasa; se conecta por SSH a la VPS, hace `git pull` y reconstruye los contenedores.
3. Los secrets de conexión (host, usuario, clave SSH) viven en GitHub Secrets, nunca en el repo.

## Success Criteria

- Un push a `main` ejecuta tests y actualiza la VPS automáticamente.
- Un push con tests rotos **no** despliega.
- Ningún secret queda trackeado en el repositorio.
