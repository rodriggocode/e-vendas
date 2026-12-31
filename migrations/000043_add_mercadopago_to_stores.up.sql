-- Migration: 000043_add_mercadopago_to_stores
-- Description: Add Mercado Pago fields to stores table
-- Each lojista terá suas próprias credenciais Merchant Account

ALTER TABLE stores ADD COLUMN IF NOT EXISTS mp_client_id VARCHAR(255) COMMENT 'Client ID da aplicação Mercado Pago';
ALTER TABLE stores ADD COLUMN IF NOT EXISTS mp_client_secret VARCHAR(255) COMMENT 'Client Secret da aplicação Mercado Pago';
ALTER TABLE stores ADD COLUMN IF NOT EXISTS mp_access_token TEXT COMMENT 'Access Token da conta da loja no MP';
ALTER TABLE stores ADD COLUMN IF NOT EXISTS mp_preference_id VARCHAR(255) COMMENT 'ID da última preferência criada';
ALTER TABLE stores ADD COLUMN IF NOT EXISTS mp_onboarding_status VARCHAR(50) DEFAULT 'pending' COMMENT 'Status: pending, connected, error';
