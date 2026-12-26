-- Vendedor: codigo de login (alternativa ao e-mail) + folga/horarios na vinculacao loja-usuario.
-- email deixa de ser obrigatorio (login pode ser por login_code); unicidade preservada quando informado.
ALTER TABLE users
  ALTER COLUMN email DROP NOT NULL;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS login_code VARCHAR(60);

-- Unico quando informado (permite NULLs repetidos).
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_login_code ON users (lower(login_code)) WHERE login_code IS NOT NULL;

ALTER TABLE store_users
  ADD COLUMN IF NOT EXISTS day_off BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS shift_start TIME,
  ADD COLUMN IF NOT EXISTS shift_end TIME;
