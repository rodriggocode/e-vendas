ALTER TABLE store_users
  DROP COLUMN IF EXISTS shift_end,
  DROP COLUMN IF EXISTS shift_start,
  DROP COLUMN IF EXISTS day_off;

DROP INDEX IF EXISTS uq_users_login_code;

ALTER TABLE users
  DROP COLUMN IF EXISTS login_code;

-- Reverter NOT NULL so e seguro se nao houver emails nulos.
ALTER TABLE users
  ALTER COLUMN email SET NOT NULL;
