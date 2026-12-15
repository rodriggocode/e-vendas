-- Tipo da chave Pix da loja: a coluna pix_key (000004) sozinho nao diz
-- se o texto e CPF, CNPJ, e-mail, telefone ou chave aleatoria — e cada
-- tipo tem formato/normalizacao proprios na validacao do cadastro.
-- Chave legada preenchida na mao (sem tipo) ganha o tipo pelo formato;
-- formato nao reconhecivel e limpo (o lojista recadastra pela tela):
-- a coluna nunca foi exposta pela API, nao ha chave valida sem dono.
ALTER TABLE stores
  ADD COLUMN pix_key_type VARCHAR(20);

UPDATE stores
SET pix_key_type = CASE
  WHEN pix_key LIKE '%@%' THEN 'email'
  WHEN pix_key ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN 'random'
  WHEN length(regexp_replace(pix_key, '[^0-9]', '', 'g')) = 14 THEN 'cnpj'
  WHEN length(regexp_replace(pix_key, '[^0-9]', '', 'g')) = 11 THEN 'cpf'
  WHEN length(regexp_replace(pix_key, '[^0-9]', '', 'g')) >= 12 THEN 'phone'
  ELSE NULL
END
WHERE pix_key IS NOT NULL AND pix_key <> '';

UPDATE stores SET pix_key = NULL
WHERE pix_key IS NOT NULL AND pix_key <> '' AND pix_key_type IS NULL;

ALTER TABLE stores
  ADD CONSTRAINT stores_pix_key_type_chk
    CHECK (pix_key_type IS NULL OR pix_key_type IN ('cpf', 'cnpj', 'email', 'phone', 'random')),
  ADD CONSTRAINT stores_pix_key_pair_chk
    CHECK (
      (pix_key IS NULL AND pix_key_type IS NULL)
      OR (pix_key IS NOT NULL AND pix_key <> '' AND pix_key_type IS NOT NULL)
    );
