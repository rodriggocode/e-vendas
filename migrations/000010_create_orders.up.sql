CREATE TABLE orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL REFERENCES stores (id) ON DELETE RESTRICT,
  customer_id UUID NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
  number BIGINT NOT NULL DEFAULT 0,
  tracking_code VARCHAR(255) NOT NULL UNIQUE,
  status VARCHAR(30) NOT NULL DEFAULT 'pending',
  fulfillment_type VARCHAR(20) NOT NULL,
  payment_method VARCHAR(30) NOT NULL,
  payment_status VARCHAR(20) NOT NULL DEFAULT 'pending',
  paid_at TIMESTAMPTZ,
  subtotal_cents BIGINT NOT NULL DEFAULT 0,
  discount_cents BIGINT NOT NULL DEFAULT 0,
  shipping_cents BIGINT NOT NULL DEFAULT 0,
  total_cents BIGINT NOT NULL DEFAULT 0,
  notes TEXT,
  shipping_address JSONB,
  change_for_cents BIGINT,
  cancel_reason TEXT,
  confirmed_at TIMESTAMPTZ,
  preparing_at TIMESTAMPTZ,
  ready_at TIMESTAMPTZ,
  out_for_delivery_at TIMESTAMPTZ,
  delivered_at TIMESTAMPTZ,
  cancelled_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (store_id, number),
  UNIQUE (id, store_id),
  CONSTRAINT orders_tracking_len CHECK (length(tracking_code) >= 16),
  CONSTRAINT orders_status CHECK (status IN ('pending', 'confirmed', 'preparing', 'ready', 'out_for_delivery', 'delivered', 'cancelled')),
  CONSTRAINT orders_fulfillment CHECK (fulfillment_type IN ('pickup', 'delivery')),
  CONSTRAINT orders_payment_method CHECK (payment_method IN ('pix', 'cash', 'card_on_delivery')),
  CONSTRAINT orders_payment_status CHECK (payment_status IN ('pending', 'paid', 'cancelled')),
  CONSTRAINT orders_total CHECK (total_cents = subtotal_cents - discount_cents + shipping_cents),
  CONSTRAINT orders_change_for CHECK (change_for_cents IS NULL OR (payment_method = 'cash' AND change_for_cents >= total_cents)),
  CONSTRAINT orders_cancel_reason CHECK (cancel_reason IS NULL OR status = 'cancelled'),
  CONSTRAINT orders_delivery_address CHECK (fulfillment_type <> 'delivery' OR shipping_address IS NOT NULL)
);

CREATE INDEX orders_store_status_idx ON orders (store_id, status);
CREATE INDEX orders_store_created_idx ON orders (store_id, created_at DESC);
CREATE INDEX orders_customer_idx ON orders (customer_id);

CREATE OR REPLACE FUNCTION set_order_number()
RETURNS TRIGGER AS $$
BEGIN
  NEW.number := nextval(('orders_number_seq_' || NEW.store_id::text)::regclass);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER orders_set_number
  BEFORE INSERT ON orders
  FOR EACH ROW EXECUTE FUNCTION set_order_number();

CREATE TRIGGER orders_set_updated_at
  BEFORE UPDATE ON orders
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE OR REPLACE FUNCTION orders_create_store_sequence()
RETURNS TRIGGER AS $$
BEGIN
  EXECUTE format('CREATE SEQUENCE IF NOT EXISTS %I', 'orders_number_seq_' || NEW.id::text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER stores_create_order_sequence
  AFTER INSERT ON stores
  FOR EACH ROW EXECUTE FUNCTION orders_create_store_sequence();
