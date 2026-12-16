-- Volta payments/webhook_events e os CHECKs de orders/stores ao estado
-- da 000010/000004. Se ja houver pedido com credit_card/debit_card ou
-- payment_status rejected/expired/refunded, o restore do CHECK falha de
-- proposito: nao converte dado financeiro em silencio.
DROP INDEX IF EXISTS orders_payment_status_idx;

ALTER TABLE stores
  DROP CONSTRAINT stores_methods_valid,
  ADD CONSTRAINT stores_methods_valid
    CHECK (accepted_payment_methods <@ ARRAY['pix', 'cash', 'card_on_delivery']::text[]);

ALTER TABLE orders
  DROP CONSTRAINT orders_payment_status,
  ADD CONSTRAINT orders_payment_status
    CHECK (payment_status IN ('pending', 'paid', 'cancelled'));

ALTER TABLE orders
  DROP CONSTRAINT orders_payment_method,
  ADD CONSTRAINT orders_payment_method
    CHECK (payment_method IN ('pix', 'cash', 'card_on_delivery'));

DROP TABLE IF EXISTS payment_webhook_events;
DROP TABLE IF EXISTS payments;
