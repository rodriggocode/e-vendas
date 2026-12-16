-- Documento do cliente com nome claro: o tax_id generico da 000009 passa
-- a se chamar cpf_cnpj no CRUD de clientes. CPF (11 digitos) ou CNPJ
-- (14 digitos), gravado so com digitos: pontuacao de formatacao-digitacao
-- (., /, - e espaco) e removida na normalizacao abaixo; quem digita letra
-- e recusado na validacao da API (422), nao chega aqui.
-- Unicidade continua por loja (indice parcial da 000019, so renomeado).
ALTER TABLE customers RENAME COLUMN tax_id TO cpf_cnpj;

ALTER INDEX customers_store_tax_id_unique RENAME TO customers_store_cpf_cnpj_unique;

UPDATE customers
SET cpf_cnpj = NULLIF(regexp_replace(cpf_cnpj, '[^0-9]', '', 'g'), '')
WHERE cpf_cnpj IS NOT NULL;

ALTER TABLE customers ALTER COLUMN cpf_cnpj TYPE VARCHAR(14);

ALTER TABLE customers
  ADD CONSTRAINT customers_cpf_cnpj_chk
    CHECK (cpf_cnpj IS NULL OR cpf_cnpj ~ '^([0-9]{11}|[0-9]{14})$');
