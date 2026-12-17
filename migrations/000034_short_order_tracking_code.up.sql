-- Código de acompanhamento curto e aleatório (ex.: #7K2V): relaxa a
-- exigência de 16+ caracteres da 000010. A unicidade continua garantida
-- por orders_tracking_code_key.
ALTER TABLE orders DROP CONSTRAINT orders_tracking_len;
ALTER TABLE orders ADD CONSTRAINT orders_tracking_len CHECK (length(tracking_code) >= 5);
