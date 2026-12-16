-- Lembretes de cobranca da plataforma (SaaS): todo mes, dias antes do
-- vencimento o sistema avisa o lojista; depois do prazo, avisa que
-- venceu e que a loja fica suspensa ate o pagamento em aberto ser
-- regularizado. A suspensao em si continua manual (admin).
-- stores.payment_due_day: dia do mes do vencimento (1..28).
ALTER TABLE stores
  ADD COLUMN payment_due_day INTEGER NOT NULL DEFAULT 10,
  ADD CONSTRAINT stores_payment_due_day_chk
    CHECK (payment_due_day BETWEEN 1 AND 28);

-- Registro de cada lembrete enviado: a UNIQUE e a trava de
-- idempotencia (o worker pode rodar toda hora sem repetir aviso).
CREATE TABLE billing_notifications (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL REFERENCES stores (id) ON DELETE CASCADE,
  kind VARCHAR(20) NOT NULL,
  cycle_month VARCHAR(7) NOT NULL,
  channel VARCHAR(20) NOT NULL DEFAULT 'email',
  recipient VARCHAR(255) NOT NULL,
  sent_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT billing_notifications_kind_chk
    CHECK (kind IN ('due_soon', 'overdue')),
  CONSTRAINT billing_notifications_cycle_chk
    CHECK (cycle_month ~ '^[0-9]{4}-[0-9]{2}$'),
  CONSTRAINT billing_notifications_unique
    UNIQUE (store_id, kind, cycle_month, channel)
);

CREATE INDEX billing_notifications_store_idx
  ON billing_notifications (store_id, sent_at DESC);
