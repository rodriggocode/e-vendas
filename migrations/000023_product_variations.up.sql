-- Variacoes de produto cadastradas pelo lojista (Roupas/Calcados):
-- cores com foto daquela cor (o que o cliente ve ao escolher a cor) e
-- tamanhos disponiveis do produto. Padrao de FK composta (product_id,
-- store_id) de 000007/000018: variacao nunca vaza entre lojas.
CREATE TABLE product_colors (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL,
  product_id UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  hex VARCHAR(9) NOT NULL DEFAULT '',
  image_url TEXT,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT product_colors_hex_len CHECK (length(hex) <= 9),
  CONSTRAINT product_colors_name_len CHECK (length(name) BETWEEN 1 AND 255),
  CONSTRAINT product_colors_product_store_fk
    FOREIGN KEY (product_id, store_id) REFERENCES products (id, store_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX product_colors_name_lower_unique
  ON product_colors (product_id, lower(name));

CREATE INDEX product_colors_product_sort_idx
  ON product_colors (product_id, sort_order);

CREATE TABLE product_sizes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  store_id UUID NOT NULL,
  product_id UUID NOT NULL,
  size VARCHAR(32) NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT product_sizes_size_len CHECK (length(size) BETWEEN 1 AND 32),
  CONSTRAINT product_sizes_product_store_fk
    FOREIGN KEY (product_id, store_id) REFERENCES products (id, store_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX product_sizes_size_lower_unique
  ON product_sizes (product_id, lower(size));

CREATE INDEX product_sizes_product_sort_idx
  ON product_sizes (product_id, sort_order);
