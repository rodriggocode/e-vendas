-- Reverte 000037. ATENCAO: falha se ja existirem vinculos com role 'seller'.
ALTER TABLE store_users DROP CONSTRAINT IF EXISTS store_users_role;
ALTER TABLE store_users
  ADD CONSTRAINT store_users_role CHECK (role IN ('owner', 'staff'));

DROP INDEX IF EXISTS store_users_id_key;
ALTER TABLE store_users
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS id;
