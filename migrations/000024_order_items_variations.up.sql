-- Item do pedido ganha o retrato da compra que o front ja monta:
-- cor e tamanho escolhidos (texto, snapshot do cadastro do lojista) e a
-- forma de recebimento DAQUELE item (entrega ou retirada, escolhida no
-- modal). O pedido continua tendo fulfillment_type "geral" derivado:
-- 'delivery' se algum item e entrega, senao 'pickup' (compatibilidade
-- com painel/notificacoes ja escritos).
-- A unicidade antiga (order_id, product_id) nao comportava o mesmo
-- produto em cores/tamanhos/formas diferentes: passa a incluir os tres.
ALTER TABLE order_items
  ADD COLUMN color VARCHAR(255) NOT NULL DEFAULT '',
  ADD COLUMN size VARCHAR(32) NOT NULL DEFAULT '',
  ADD COLUMN fulfillment_type VARCHAR(20) NOT NULL DEFAULT 'delivery';

ALTER TABLE order_items
  ADD CONSTRAINT order_items_fulfillment_chk
    CHECK (fulfillment_type IN ('pickup', 'delivery'));

ALTER TABLE order_items DROP CONSTRAINT IF EXISTS order_items_order_id_product_id_key;

CREATE UNIQUE INDEX order_items_order_product_variation_unique
  ON order_items (order_id, product_id, lower(color), lower(size), fulfillment_type);
