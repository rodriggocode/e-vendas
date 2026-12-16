-- Volta o nome generico tax_id (000009). Os digitos ja normalizados
-- continuam valendo como documento; so o nome da coluna/indice volta.
ALTER TABLE customers DROP CONSTRAINT IF EXISTS customers_cpf_cnpj_chk;

ALTER TABLE customers ALTER COLUMN cpf_cnpj TYPE VARCHAR(255);

ALTER INDEX customers_store_cpf_cnpj_unique RENAME TO customers_store_tax_id_unique;

ALTER TABLE customers RENAME COLUMN cpf_cnpj TO tax_id;
