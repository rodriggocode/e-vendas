-- Cliente passa a ser por loja (store_id) e pode vincular a conta de login
-- (user_id anulavel): quem compra sem conta nao tem user; quem loga, vincula.
-- Unicidades globais anteriores (email/telefone/documento) viram por loja.
ALTER TABLE customers
  ADD COLUMN store_id UUID REFERENCES stores (id) ON DELETE RESTRICT,
  ADD COLUMN user_id INTEGER REFERENCES users (id) ON DELETE SET NULL;

DROP INDEX IF EXISTS customers_email_lower_unique;
DROP INDEX IF EXISTS customers_tax_id_unique;
DROP INDEX IF EXISTS customers_phone_unique;

CREATE UNIQUE INDEX customers_store_email_unique
  ON customers (store_id, lower(email)) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX customers_store_phone_unique
  ON customers (store_id, phone) WHERE phone IS NOT NULL;
CREATE UNIQUE INDEX customers_store_tax_id_unique
  ON customers (store_id, tax_id) WHERE tax_id IS NOT NULL;
CREATE UNIQUE INDEX customers_store_user_unique
  ON customers (store_id, user_id) WHERE user_id IS NOT NULL;

CREATE INDEX customers_user_idx ON customers (user_id);
CREATE INDEX customers_store_idx ON customers (store_id);
