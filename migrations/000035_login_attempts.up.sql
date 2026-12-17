-- Bloqueio temporario de login (DEV-62): falhas consecutivas por e-mail
-- (guardado como hash SHA-256, nunca em claro) e IP. O usecase limpa as
-- falhas no login valido e so considera as da janela recente.
CREATE TABLE login_attempts (
    id BIGSERIAL PRIMARY KEY,
    email_hash CHAR(64) NOT NULL,
    ip VARCHAR(64) NOT NULL DEFAULT '',
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_login_attempts_email_time
    ON login_attempts (email_hash, attempted_at DESC);
