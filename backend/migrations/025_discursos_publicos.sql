-- Migration: 025_discursos_publicos.sql
-- Description: Tabla para registrar discursos públicos entrantes (visitantes) y salientes

CREATE TABLE IF NOT EXISTS discursos_publicos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tipo VARCHAR(20) NOT NULL CHECK (tipo IN ('entrante', 'saliente')),
    fecha DATE NOT NULL,
    titulo VARCHAR(255) NOT NULL,
    numero_bosquejo VARCHAR(20) NOT NULL DEFAULT '',
    cancion VARCHAR(50) NOT NULL DEFAULT '',
    orador VARCHAR(150) NOT NULL DEFAULT '',
    congregacion VARCHAR(150) NOT NULL DEFAULT '',
    observaciones TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_discursos_publicos_fecha ON discursos_publicos(fecha DESC);
CREATE INDEX IF NOT EXISTS idx_discursos_publicos_tipo ON discursos_publicos(tipo);
