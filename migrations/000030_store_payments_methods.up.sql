-- Decisao do Rodrigo (2026-12-15): a plataforma recebe dos lojistas
-- SO por Pix ou cartao de debito. A restricao da 000029 aceitava
-- cash/transfer/card/other; aqui ela passa a valer pix/debit apenas.
ALTER TABLE store_payments
  DROP CONSTRAINT store_payments_method_chk,
  ADD CONSTRAINT store_payments_method_chk
    CHECK (method IN ('pix', 'debit'));
