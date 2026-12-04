CREATE TABLE products (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL REFERENCES stores (id) ON DELETE RESTRICT,
  category_id UUID NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  sku VARCHAR(255),
  price_cents BIGINT NOT NULL,
  stock_quantity INTEGER,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT products_price_nonneg CHECK (price_cents >= 0),
  CONSTRAINT products_stock_nonneg CHECK (stock_quantity IS NULL OR stock_quantity >= 0),
  UNIQUE (store_id, sku),
  UNIQUE (id, store_id)
);

CREATE INDEX products_store_active_idx ON products (store_id, active);
CREATE INDEX products_category_idx ON products (category_id);

CREATE TRIGGER products_set_updated_at
  BEFORE UPDATE ON products
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
