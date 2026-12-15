-- Outbox de avisos ao cliente sobre o pedido (whatsapp/email).
-- A mudanca de status grava a notificacao na mesma transacao; um worker
-- separado envia e marca sent/failed, sem travar o painel do lojista.
CREATE TABLE order_notifications (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  order_id UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
  store_id UUID NOT NULL REFERENCES stores (id) ON DELETE CASCADE,
  customer_id UUID NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
  channel VARCHAR(20) NOT NULL,
  destination VARCHAR(255) NOT NULL,
  event VARCHAR(30) NOT NULL,
  to_status VARCHAR(30) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  attempts INTEGER NOT NULL DEFAULT 0,
  provider_message_id TEXT,
  last_error TEXT,
  available_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  sent_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT order_notifications_channel_chk CHECK (channel IN ('whatsapp', 'email')),
  CONSTRAINT order_notifications_status_chk CHECK (status IN ('pending', 'processing', 'sent', 'failed')),
  CONSTRAINT order_notifications_event_chk CHECK (event IN ('received', 'confirmed', 'preparing', 'ready', 'out_for_delivery', 'delivered', 'cancelled')),
  CONSTRAINT order_notifications_attempts_nonneg CHECK (attempts >= 0),
  CONSTRAINT order_notifications_unique_event UNIQUE (order_id, channel, to_status, destination)
);

CREATE INDEX order_notifications_claim_idx
  ON order_notifications (status, available_at, created_at);

CREATE TRIGGER order_notifications_set_updated_at
  BEFORE UPDATE ON order_notifications
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
