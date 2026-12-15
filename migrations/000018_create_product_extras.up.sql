-- Adicionais por produto (ex.: molho, queijo extra), cadastrados pelo lojista.
-- A FK composta (product_id, store_id) impede extra de produto de outra loja,
-- mesmo padrao de products (000007) e order_items (000011).
CREATE TABLE product_extras (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL,
  product_id UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  price_cents BIGINT NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT product_extras_price_nonneg CHECK (price_cents >= 0),
  CONSTRAINT product_extras_sort_order_nonneg CHECK (sort_order >= 0),
  CONSTRAINT product_extras_product_store_fk
    FOREIGN KEY (product_id, store_id) REFERENCES products (id, store_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX product_extras_name_lower_unique
  ON product_extras (product_id, lower(name));

CREATE INDEX product_extras_product_active_sort_idx
  ON product_extras (product_id, active, sort_order);

CREATE TRIGGER product_extras_set_updated_at
  BEFORE UPDATE ON product_extras
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
