-- Reverte 000022 (pressupoe rollback em base sem produtos nas categorias novas).
DELETE FROM categories WHERE slug IN ('mercearia', 'construcao', 'calcados', 'pecas', 'padaria');

UPDATE categories SET sort_order = 1 WHERE slug = 'lanches';
UPDATE categories SET sort_order = 2 WHERE slug = 'roupas';
UPDATE categories SET sort_order = 3 WHERE slug = 'doces';
UPDATE categories SET sort_order = 5 WHERE slug = 'pet';
UPDATE categories SET sort_order = 6 WHERE slug = 'beleza';
UPDATE categories SET sort_order = 7 WHERE slug = 'bebidas';
UPDATE categories SET sort_order = 8 WHERE slug = 'servicos';

UPDATE categories SET active = true WHERE slug IN ('doces', 'pet', 'beleza', 'servicos');

UPDATE categories SET name = 'Casa', slug = 'casa', sort_order = 4 WHERE slug = 'acougue';
