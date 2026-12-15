-- Convites de loja: o admin gera um link unico para o lojista preencher
-- tudo (conta + dados da loja) e nascer pending. Gravamos so o SHA-256
-- (hex, 64 chars) do token; o token puro aparece uma vez, na criacao.
-- Expiracao e derivada de expires_at (nao viramos status 'expired' na
-- mao): status guardado e pending/accepted/revoked, e o accept recusa
-- token com expires_at no passado. Aceite grava store+user juntos, na
-- mesma transacao que cria a loja e o vinculo store_users do dono.
CREATE TABLE store_invites (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  token_hash VARCHAR(64) NOT NULL UNIQUE,
  email VARCHAR(255),
  name VARCHAR(255),
  phone VARCHAR(255),
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  expires_at TIMESTAMPTZ NOT NULL,
  accepted_store_id UUID REFERENCES stores (id) ON DELETE SET NULL,
  accepted_user_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
  created_by INTEGER NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT store_invites_token_hash_chk
    CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  CONSTRAINT store_invites_status_chk
    CHECK (status IN ('pending', 'accepted', 'revoked')),
  CONSTRAINT store_invites_accepted_pair_chk
    CHECK (
      (accepted_store_id IS NULL AND accepted_user_id IS NULL AND status <> 'accepted')
      OR (accepted_store_id IS NOT NULL AND accepted_user_id IS NOT NULL AND status = 'accepted')
    ),
  CONSTRAINT store_invites_expires_after_created_chk
    CHECK (expires_at > created_at)
);

CREATE UNIQUE INDEX store_invites_accepted_store_unique
  ON store_invites (accepted_store_id) WHERE accepted_store_id IS NOT NULL;

CREATE INDEX store_invites_status_expires_idx
  ON store_invites (status, expires_at);

CREATE INDEX store_invites_created_by_idx
  ON store_invites (created_by);

CREATE TRIGGER store_invites_set_updated_at
  BEFORE UPDATE ON store_invites
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
