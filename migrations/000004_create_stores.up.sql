CREATE TABLE stores (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL UNIQUE,
  description TEXT,
  whatsapp VARCHAR(255),
  address_line TEXT,
  neighborhood VARCHAR(255),
  city VARCHAR(255),
  state CHAR(2),
  logo_url TEXT,
  opening_hours JSONB,
  accepts_pickup BOOLEAN NOT NULL DEFAULT FALSE,
  accepts_delivery BOOLEAN NOT NULL DEFAULT FALSE,
  delivery_fee_cents BIGINT NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  rejection_reason TEXT,
  min_order_cents BIGINT NOT NULL DEFAULT 0,
  prep_time_min INTEGER,
  delivery_time_min INTEGER,
  pix_key VARCHAR(255),
  payment_instructions TEXT,
  accepted_payment_methods TEXT[] NOT NULL,
  paused BOOLEAN NOT NULL DEFAULT FALSE,
  order_seq BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT stores_slug_format CHECK (slug ~ '^[a-z0-9-]+$'),
  CONSTRAINT stores_status CHECK (status IN ('pending', 'active', 'suspended', 'rejected')),
  CONSTRAINT stores_rejection_reason CHECK (status <> 'rejected' OR rejection_reason IS NOT NULL),
  CONSTRAINT stores_accepts CHECK (accepts_pickup OR accepts_delivery),
  CONSTRAINT stores_methods_nonempty CHECK (cardinality(accepted_payment_methods) > 0),
  CONSTRAINT stores_methods_valid CHECK (accepted_payment_methods <@ ARRAY['pix', 'cash', 'card_on_delivery']::text[]),
  CONSTRAINT stores_delivery_fee_nonneg CHECK (delivery_fee_cents >= 0),
  CONSTRAINT stores_min_order_nonneg CHECK (min_order_cents >= 0)
);

CREATE INDEX stores_city_status_idx ON stores (city, status);

CREATE TRIGGER stores_set_updated_at
  BEFORE UPDATE ON stores
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
