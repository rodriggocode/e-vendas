package login

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// oauthStateStore guarda o hash dos states OAuth emitidos para consumo
// atomico (single-use). Em uma unica instancia basta memoria; com multiplas
// replicas, mover para a tabela oauth_states no Postgres.
type oauthStateStore struct {
	mu      sync.Mutex
	entries map[string]time.Time
}

var estadosOAuth = &oauthStateStore{entries: make(map[string]time.Time)}

func hashEstado(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

func (s *oauthStateStore) emitir(state string, ttl time.Duration) {
	chave := hashEstado(state)
	agora := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, exp := range s.entries {
		if exp.Before(agora) {
			delete(s.entries, k)
		}
	}
	s.entries[chave] = agora.Add(ttl)
}

// consumir remove o state atomicamente; devolve true somente na primeira vez
// e enquanto nao expirado.
func (s *oauthStateStore) consumir(state string) bool {
	chave := hashEstado(state)
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.entries[chave]
	delete(s.entries, chave)
	return ok && time.Now().Before(exp)
}
