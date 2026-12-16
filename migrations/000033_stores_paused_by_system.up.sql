-- Pausa automatica por falta de pagamento (SaaS): o worker pausa a
-- loja vencida sem quitacao e marca a origem aqui. Pausa manual
-- (dono ou admin pelo painel) zera a marca — manual sempre vence o
-- automatico. Ao quitar o ciclo, o sistema so reabre o que ele pausou.
ALTER TABLE stores
  ADD COLUMN paused_by_system BOOLEAN NOT NULL DEFAULT FALSE;
