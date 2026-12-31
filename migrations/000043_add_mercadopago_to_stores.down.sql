-- Migration: 000043_add_mercadopago_to_stores (down)
-- Description: Revert Mercado Pago fields from stores table

ALTER TABLE stores DROP COLUMN IF EXISTS mp_client_id;
ALTER TABLE stores DROP COLUMN IF EXISTS mp_client_secret;
ALTER TABLE stores DROP COLUMN IF EXISTS mp_access_token;
ALTER TABLE stores DROP COLUMN IF EXISTS mp_preference_id;
ALTER TABLE stores DROP COLUMN IF EXISTS mp_onboarding_status;
