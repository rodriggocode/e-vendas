-- Decisao do Rodrigo (2026-12-15, ajuste da 000030): alem de Pix e
-- debito, a plataforma tambem recebe em dinheiro e credito.
ALTER TABLE store_payments
  DROP CONSTRAINT store_payments_method_chk,
  ADD CONSTRAINT store_payments_method_chk
    CHECK (method IN ('pix', 'debit', 'cash', 'credit'));
