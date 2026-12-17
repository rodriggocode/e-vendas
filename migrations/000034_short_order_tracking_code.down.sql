-- Volta a exigir 16+ caracteres (pedidos com código curto precisam ser
-- limpos antes de rodar este down).
ALTER TABLE orders DROP CONSTRAINT orders_tracking_len;
ALTER TABLE orders ADD CONSTRAINT orders_tracking_len CHECK (length(tracking_code) >= 16);
