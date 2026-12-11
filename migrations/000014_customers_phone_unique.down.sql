DROP INDEX IF EXISTS customers_phone_unique;

CREATE INDEX customers_phone_idx ON customers (phone);
