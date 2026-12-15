-- Snapshot dos adicionais escolhidos no pedido (nome/preco da epoca da compra).
-- A FK composta (order_item_id, order_id) amarra o extra ao item certo do pedido.
ALTER TABLE order_items
  ADD CONSTRAINT order_items_id_order_unique UNIQUE (id, order_id);

CREATE TABLE order_item_extras (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  order_id UUID NOT NULL,
  order_item_id UUID NOT NULL,
  store_id UUID NOT NULL,
  product_id UUID NOT NULL,
  product_extra_id UUID REFERENCES product_extras (id) ON DELETE SET NULL,
  name VARCHAR(255) NOT NULL,
  unit_price_cents BIGINT NOT NULL,
  quantity INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT order_item_extras_price_nonneg CHECK (unit_price_cents >= 0),
  CONSTRAINT order_item_extras_quantity_pos CHECK (quantity > 0),
  CONSTRAINT order_item_extras_item_order_fk
    FOREIGN KEY (order_item_id, order_id) REFERENCES order_items (id, order_id) ON DELETE CASCADE,
  CONSTRAINT order_item_extras_order_store_fk
    FOREIGN KEY (order_id, store_id) REFERENCES orders (id, store_id) ON DELETE CASCADE,
  CONSTRAINT order_item_extras_product_store_fk
    FOREIGN KEY (product_id, store_id) REFERENCES products (id, store_id) ON DELETE RESTRICT
);

CREATE INDEX order_item_extras_order_idx ON order_item_extras (order_id);
CREATE INDEX order_item_extras_item_idx ON order_item_extras (order_item_id);
