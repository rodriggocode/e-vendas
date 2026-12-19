ALTER TABLE orders
  ADD COLUMN user_id INTEGER REFERENCES users (id) ON DELETE SET NULL;

CREATE INDEX orders_user_id_idx ON orders (user_id);
CREATE INDEX orders_store_user_created_idx ON orders (store_id, user_id, created_at DESC);
