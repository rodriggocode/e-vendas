-- Logica da categoria farmacia: produto com tem_receita=true so pode ser
-- vendido apos o cliente enviar a foto da receita e o farmaceutico liberar.
ALTER TABLE products ADD COLUMN tem_receita BOOLEAN NOT NULL DEFAULT FALSE;
