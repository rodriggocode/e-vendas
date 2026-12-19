DROP INDEX IF EXISTS orders_store_user_created_idx;
DROP INDEX IF EXISTS orders_user_id_idx;
ALTER TABLE orders
  DROP COLUMN user_id;
