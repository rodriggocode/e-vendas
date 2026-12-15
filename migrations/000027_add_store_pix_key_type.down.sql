-- Volta a existir so o pix_key sem tipo (000004). Os valores de chave
-- ficam como estao; so o tipo e descartado.
ALTER TABLE stores
  DROP CONSTRAINT IF EXISTS stores_pix_key_pair_chk,
  DROP CONSTRAINT IF EXISTS stores_pix_key_type_chk,
  DROP COLUMN IF EXISTS pix_key_type;
