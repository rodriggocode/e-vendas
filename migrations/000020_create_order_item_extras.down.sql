DROP TABLE IF EXISTS order_item_extras;
ALTER TABLE order_items DROP CONSTRAINT IF EXISTS order_items_id_order_unique;
