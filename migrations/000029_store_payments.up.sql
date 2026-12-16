-- Financeiro da plataforma: quanto cada lojista paga AO admin para
-- ter a loja na plataforma. stores.monthly_fee_cents e o valor mensal
-- acordado por loja (0 = sem acordo/sem mensalidade definida).
-- store_payments sao os recebimentos lancados manualmente pelo admin
-- (Pix/dinheiro/transferencia do lojista para a plataforma) — NAO sao
-- os payments de pedido (cliente -> loja, migration 000025).
-- store_id e ON DELETE SET NULL e store_name guarda o nome da epoca:
-- o historico financeiro sobrevive a exclusao da loja pelo admin.
ALTER TABLE stores
  ADD COLUMN monthly_fee_cents BIGINT NOT NULL DEFAULT 0,
  ADD CONSTRAINT stores_monthly_fee_nonneg CHECK (monthly_fee_cents >= 0);

CREATE TABLE store_payments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID REFERENCES stores (id) ON DELETE SET NULL,
  store_name VARCHAR(255) NOT NULL,
  amount_cents BIGINT NOT NULL,
  method VARCHAR(30) NOT NULL DEFAULT 'pix',
  paid_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  notes TEXT,
  registered_by INTEGER NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT store_payments_amount_positive CHECK (amount_cents > 0),
  CONSTRAINT store_payments_method_chk
    CHECK (method IN ('pix', 'cash', 'transfer', 'card', 'other'))
);

CREATE INDEX store_payments_store_paid_idx
  ON store_payments (store_id, paid_at DESC);

CREATE INDEX store_payments_paid_at_idx
  ON store_payments (paid_at DESC);

CREATE TRIGGER store_payments_set_updated_at
  BEFORE UPDATE ON store_payments
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
