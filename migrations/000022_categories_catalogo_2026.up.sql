-- Categorias do catalogo atual (decisao do Rodrigo/Enzo, 2026-12-14):
-- Lanches, Acougue, Bebidas, Mercearia, Construcao, Roupas, Calcados,
-- Pecas, Padaria. Pet/Servicos/Beleza/Doces saem da vitrine (active=false,
-- nada apagado); a antiga "Casa" vira "Acougue" mantendo a linha (FK intacta).
UPDATE categories SET name = 'Açougue', slug = 'acougue' WHERE slug = 'casa';

UPDATE categories SET active = false WHERE slug IN ('doces', 'pet', 'beleza', 'servicos');

INSERT INTO categories (id, name, slug, sort_order) VALUES
  ('00000000-0000-4000-8000-000000000009', 'Mercearia', 'mercearia', 4),
  ('00000000-0000-4000-8000-000000000010', 'Construção', 'construcao', 5),
  ('00000000-0000-4000-8000-000000000011', 'Calçados', 'calcados', 7),
  ('00000000-0000-4000-8000-000000000012', 'Peças', 'pecas', 8),
  ('00000000-0000-4000-8000-000000000013', 'Padaria', 'padaria', 9)
ON CONFLICT (slug) DO NOTHING;

UPDATE categories SET sort_order = 1 WHERE slug = 'lanches';
UPDATE categories SET sort_order = 2 WHERE slug = 'acougue';
UPDATE categories SET sort_order = 3 WHERE slug = 'bebidas';
UPDATE categories SET sort_order = 6 WHERE slug = 'roupas';
UPDATE categories SET sort_order = 90 WHERE slug IN ('doces', 'pet', 'beleza', 'servicos');
