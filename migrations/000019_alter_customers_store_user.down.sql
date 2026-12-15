DROP INDEX IF EXISTS customers_store_user_unique;
DROP INDEX IF EXISTS customers_store_tax_id_unique;
DROP INDEX IF EXISTS customers_store_phone_unique;
DROP INDEX IF EXISTS customers_store_email_unique;
DROP INDEX IF EXISTS customers_user_idx;
DROP INDEX IF EXISTS customers_store_idx;

ALTER TABLE customers DROP COLUMN user_id;
ALTER TABLE customers DROP COLUMN store_id;

CREATE UNIQUE INDEX customers_email_lower_unique ON customers (lower(email)) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX customers_tax_id_unique ON customers (tax_id) WHERE tax_id IS NOT NULL;
CREATE UNIQUE INDEX customers_phone_unique ON customers (phone) WHERE phone IS NOT NULL;
