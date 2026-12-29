-- Alinha store_users ao codigo (handler/usecase/repo de vendedores ja
-- esperavam estas colunas): id, updated_at e o papel 'seller'.
ALTER TABLE store_users
  ADD COLUMN IF NOT EXISTS id SERIAL,
  ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

CREATE UNIQUE INDEX IF NOT EXISTS store_users_id_key ON store_users (id);

ALTER TABLE store_users DROP CONSTRAINT IF EXISTS store_users_role;
ALTER TABLE store_users
  ADD CONSTRAINT store_users_role CHECK (role IN ('owner', 'staff', 'seller'));
