package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"e-vendas/internal/responses"

	"golang.org/x/time/rate"
)

const (
	maxBodyRateLimit = 1 << 20 // mesmo teto de 1 MiB do handler
	idleTTL          = 10 * time.Minute
	gcEvery          = time.Minute
)

type RateLimitConfig struct {
	IPPerMin       int
	IPBurst        int
	EmailPerMin    int
	EmailBurst     int
	TrustedProxies []string
}

type entry struct {
	lim  *rate.Limiter
	last time.Time
}

type limiter struct {
	mu     sync.Mutex
	items  map[string]*entry
	lastGC time.Time
}

func newLimiter() *limiter {
	return &limiter{items: map[string]*entry{}, lastGC: time.Now()}
}

func (l *limiter) allow(key string, perMin, burst int) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if now.Sub(l.lastGC) > gcEvery {
		for k, e := range l.items {
			if now.Sub(e.last) > idleTTL {
				delete(l.items, k)
			}
		}
		l.lastGC = now
	}

	e, ok := l.items[key]
	if !ok {
		e = &entry{lim: rate.NewLimiter(rate.Limit(float64(perMin)/60.0), burst)}
		l.items[key] = e
	}
	e.last = now

	if e.lim.Allow() {
		return true, 0
	}
	return false, time.Duration(math.Ceil(60.0/float64(perMin))) * time.Second
}

// scope separa as cotas de cada rota ("login", "register").
func RateLimit(cfg RateLimitConfig, scope string) func(http.HandlerFunc) http.HandlerFunc {
	lim := newLimiter()

	var trusted []*net.IPNet
	for _, cidr := range cfg.TrustedProxies {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			trusted = append(trusted, n)
		}
	}

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ipKey := scope + ":ip:" + hashKey(clientIP(r, trusted))
			if ok, wait := lim.allow(ipKey, cfg.IPPerMin, cfg.IPBurst); !ok {
				tooMany(w, wait)
				return
			}

			if email := emailDoCorpo(r); email != "" {
				emailKey := scope + ":email:" + hashKey(email)
				if ok, wait := lim.allow(emailKey, cfg.EmailPerMin, cfg.EmailBurst); !ok {
					tooMany(w, wait)
					return
				}
			}

			next(w, r)
		}
	}
}

func tooMany(w http.ResponseWriter, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())))
	responses.ResponseError(w, http.StatusTooManyRequests, "rate_limited",
		"muitas requisições, tente novamente em instantes")
}

// Lê o e-mail do JSON e RESTAURA o corpo para o handler. Se o corpo passar de
// 1 MiB, o resto continua no stream e o handler devolve o 413 dele.
func emailDoCorpo(r *http.Request) string {
	if r.Body == nil {
		return ""
	}

	buf, _ := io.ReadAll(io.LimitReader(r.Body, maxBodyRateLimit+1))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(buf), r.Body))

	var corpo struct {
		Email string `json:"email"`
	}
	if json.Unmarshal(buf, &corpo) != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(corpo.Email))
}

func hashKey(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Só confia no X-Forwarded-For se o peer estiver em TRUSTED_PROXIES.
func clientIP(r *http.Request, trusted []*net.IPNet) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "unknown"
	}

	for _, n := range trusted {
		if n.Contains(ip) {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				first := strings.TrimSpace(strings.Split(xff, ",")[0])
				if real := net.ParseIP(first); real != nil {
					return real.String()
				}
			}
			break
		}
	}
	return ip.String()
}

func RateLimitUser(perMin, burst int, scope string) func(http.HandlerFunc) http.HandlerFunc {
	lim := newLimiter()

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := UserIDFromContext(r.Context())
			if !ok {
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token inválido ou ausente")
				return
			}

			key := scope + ":user:" + strconv.Itoa(id)
			if allowed, wait := lim.allow(key, perMin, burst); !allowed {
				tooMany(w, wait)
				return
			}

			next(w, r)
		}
	}
}
