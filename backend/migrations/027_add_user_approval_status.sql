-- Self-registration approval workflow: existing users remain approved.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS estado_aprobacion VARCHAR(20) NOT NULL DEFAULT 'APROBADO'
        CHECK (estado_aprobacion IN ('PENDIENTE', 'APROBADO', 'RECHAZADO'));

CREATE INDEX IF NOT EXISTS idx_users_estado_aprobacion ON users (estado_aprobacion);