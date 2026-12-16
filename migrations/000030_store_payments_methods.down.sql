ALTER TABLE store_payments
  DROP CONSTRAINT store_payments_method_chk,
  ADD CONSTRAINT store_payments_method_chk
    CHECK (method IN ('pix', 'cash', 'transfer', 'card', 'other'));
