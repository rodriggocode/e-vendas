DROP TRIGGER IF EXISTS stores_create_order_sequence ON stores;
DROP FUNCTION IF EXISTS orders_create_store_sequence();
DROP TRIGGER IF EXISTS orders_set_number ON orders;
DROP TRIGGER IF EXISTS orders_set_updated_at ON orders;
DROP FUNCTION IF EXISTS set_order_number();
DROP TABLE IF EXISTS orders CASCADE;
