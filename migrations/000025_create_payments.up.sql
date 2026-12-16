-- Pagamentos: cada tentativa de cobrar um pedido e uma linha em payments
-- (dinheiro manual, Pix ou cartao via provedor). O status LOCAL do pedido
-- (orders.status) continua sendo o logistico; o financeiro mora aqui e no
-- resumo orders.payment_status. Nenhum dado sensivel de cartao entra aqui:
-- numero completo e CVV ficam so no provedor (tokenizacao); guardamos no
-- maximo bandeira e ultimos 4 digitos.
CREATE TABLE payments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  order_id UUID NOT NULL,
  store_id UUID NOT NULL,
  provider VARCHAR(50) NOT NULL DEFAULT 'manual',
  method VARCHAR(30) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  amount_cents BIGINT NOT NULL,
  provider_charge_id VARCHAR(255),
  pix_txid VARCHAR(35),
  pix_copy_paste TEXT,
  card_brand VARCHAR(30),
  card_last4 VARCHAR(4),
  failure_reason TEXT,
  expires_at TIMESTAMPTZ,
  paid_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (order_id, store_id) REFERENCES orders (id, store_id) ON DELETE CASCADE,
  CONSTRAINT payments_method_chk
    CHECK (method IN ('pix', 'cash', 'credit_card', 'debit_card', 'card_on_delivery')),
  CONSTRAINT payments_status_chk
    CHECK (status IN ('pending', 'processing', 'paid', 'rejected', 'expired', 'refunded', 'cancelled')),
  CONSTRAINT payments_amount_pos CHECK (amount_cents > 0),
  CONSTRAINT payments_card_last4_len CHECK (card_last4 IS NULL OR length(card_last4) = 4),
  CONSTRAINT payments_paid_at_chk CHECK (status <> 'paid' OR paid_at IS NOT NULL),
  CONSTRAINT payments_pix_txid_len
    CHECK (pix_txid IS NULL OR (length(pix_txid) >= 1 AND length(pix_txid) <= 35)),
  CONSTRAINT payments_pix_copy_paste_only_pix
    CHECK (method = 'pix' OR pix_copy_paste IS NULL)
);

CREATE UNIQUE INDEX payments_provider_charge_unique
  ON payments (provider, provider_charge_id) WHERE provider_charge_id IS NOT NULL;

CREATE UNIQUE INDEX payments_pix_txid_unique
  ON payments (pix_txid) WHERE pix_txid IS NOT NULL;

CREATE INDEX payments_order_idx
  ON payments (order_id, created_at);

CREATE INDEX payments_store_status_idx
  ON payments (store_id, status, created_at DESC);

CREATE INDEX payments_pending_expires_idx
  ON payments (status, expires_at) WHERE expires_at IS NOT NULL;

CREATE TRIGGER payments_set_updated_at
  BEFORE UPDATE ON payments
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Eventos de webhook dos provedores, trancados por (provider, event_id)
-- para a mesma notificacao nunca ser processada duas vezes (idempotencia).
-- payload guarda so o resumo ja sanitizado pelo handler: nunca numero de
-- cartao, CVV ou copia-e-cola completo alem do necessario a conciliacao.
CREATE TABLE payment_webhook_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  payment_id UUID REFERENCES payments (id) ON DELETE CASCADE,
  store_id UUID REFERENCES stores (id) ON DELETE CASCADE,
  provider VARCHAR(50) NOT NULL,
  provider_event_id VARCHAR(255) NOT NULL,
  event_type VARCHAR(100) NOT NULL,
  payload JSONB NOT NULL DEFAULT '{}'::jsonb,
  processed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT payment_webhook_events_unique UNIQUE (provider, provider_event_id)
);

CREATE INDEX payment_webhook_events_payment_idx
  ON payment_webhook_events (payment_id);

CREATE INDEX payment_webhook_events_unprocessed_idx
  ON payment_webhook_events (created_at) WHERE processed_at IS NULL;

CREATE TRIGGER payment_webhook_events_set_updated_at
  BEFORE UPDATE ON payment_webhook_events
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- O pedido passa a aceitar cartao de credito/debito online (alem do
-- card_on_delivery legado) e status de pagamento alem de pending/paid/
-- cancelled. A loja tambem passa a poder anunciar esses metodos.
ALTER TABLE orders
  DROP CONSTRAINT orders_payment_method,
  ADD CONSTRAINT orders_payment_method
    CHECK (payment_method IN ('pix', 'cash', 'credit_card', 'debit_card', 'card_on_delivery'));

ALTER TABLE orders
  DROP CONSTRAINT orders_payment_status,
  ADD CONSTRAINT orders_payment_status
    CHECK (payment_status IN ('pending', 'paid', 'rejected', 'expired', 'refunded', 'cancelled'));

CREATE INDEX orders_payment_status_idx
  ON orders (store_id, payment_status);

ALTER TABLE stores
  DROP CONSTRAINT stores_methods_valid,
  ADD CONSTRAINT stores_methods_valid
    CHECK (accepted_payment_methods <@ ARRAY['pix', 'cash', 'credit_card', 'debit_card', 'card_on_delivery']::text[]);
