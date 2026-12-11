-- Telefone é a identidade do cliente no checkout: um número, um cliente.
-- Normaliza formatos diferentes do mesmo número antes de criar o índice único.
UPDATE customers
SET phone = NULLIF(regexp_replace(phone, '\D', '', 'g'), '')
WHERE phone IS NOT NULL;

DROP INDEX IF EXISTS customers_phone_idx;

CREATE UNIQUE INDEX customers_phone_unique
  ON customers (phone)
  WHERE phone IS NOT NULL;
