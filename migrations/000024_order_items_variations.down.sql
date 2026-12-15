-- Reverte 000024. Linhas duplicadas por (order, product) nao cabem na
-- unicidade antiga: ficam as mais antigas (created_at, id).
DELETE FROM order_items o
USING order_items d
WHERE o.order_id = d.order_id
  AND o.product_id = d.product_id
  AND o.id <> d.id
  AND (d.created_at, d.id) < (o.created_at, o.id);

DROP INDEX IF EXISTS order_items_order_product_variation_unique;

ALTER TABLE order_items DROP CONSTRAINT IF EXISTS order_items_fulfillment_chk;

ALTER TABLE order_items
  ADD CONSTRAINT order_items_order_id_product_id_key UNIQUE (order_id, product_id);

ALTER TABLE order_items
  DROP COLUMN IF EXISTS color,
  DROP COLUMN IF EXISTS size,
  DROP COLUMN IF EXISTS fulfillment_type;
