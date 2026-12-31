package login

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"e-vendas/internal/config"
	"e-vendas/internal/domain"
	logindomain "e-vendas/internal/domain/login"
	"e-vendas/internal/handler/login/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
	loginusecase "e-vendas/internal/usecase/login"
)

var codigoFuncionarioRe = regexp.MustCompile(`^[0-9]{7}$`)

const googleOAuthCookieTTL = 10 * 60 // 10 minutos

type LoginHandler struct {
	loginUseCase *loginusecase.LoginUseCase
	secureCookie bool
	cfg          *config.Config
}

func NewLoginHandler(loginUsecase *loginusecase.LoginUseCase, secureCookie bool, cfg *config.Config) *LoginHandler {
	return &LoginHandler{loginUseCase: loginUsecase, secureCookie: secureCookie, cfg: cfg}
}

func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.LoginRequest
	if !decodeLoginBody(w, r, &request) {
		return
	}

	if request.Email == "" || request.Password == "" {
		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"validation_error",
			"email e senha sao obrigatorios",
		)
		return
	}

	user, token, err := h.loginUseCase.Login(
		r.Context(),
		request.Email,
		request.Password,
		request.Lembrar,
		ipDaRequisicao(r),
	)
	h.responderLogin(w, r, user, token, err, "users.login")
}

// LoginFuncionario autentica EXCLUSIVAMENTE por código de 7 dígitos
// (users.login_code). E-mails são recusados com 400 — a tela de funcionário
// não aceita credencial de cliente.
func (h *LoginHandler) LoginFuncionario(w http.ResponseWriter, r *http.Request) {
	var request dto.FuncionarioLoginRequest
	if !decodeLoginBody(w, r, &request) {
		return
	}

	if !codigoFuncionarioRe.MatchString(request.Codigo) || request.Password == "" {
		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"validation_error",
			"codigo de 7 digitos e senha sao obrigatorios",
		)
		return
	}

	user, token, err := h.loginUseCase.LoginByCode(
		r.Context(),
		request.Codigo,
		request.Password,
		request.Lembrar,
		ipDaRequisicao(r),
	)
	h.responderLogin(w, r, user, token, err, "users.login_by_code")
}

func (h *LoginHandler) responderLogin(w http.ResponseWriter, r *http.Request, user domain.User, token string, err error, op string) {
	if err != nil {
		var tooMany *logindomain.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			segundos := int(math.Ceil(tooMany.RetryAfter.Seconds()))
			if segundos < 1 {
				segundos = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(segundos))
			responses.ResponseError(
				w,
				http.StatusTooManyRequests,
				"rate_limited",
				"muitas tentativas de login, tente novamente em instantes",
			)
			return
		}

		if errors.Is(err, logindomain.ErrInvalidCredentials) ||
			errors.Is(err, logindomain.ErrInactiveUser) {
			responses.ResponseError(
				w,
				http.StatusUnauthorized,
				"invalid_credentials",
				"email ou senha invalidos",
			)
			return
		}

		shared.LogErroInterno(r.Context(), op, err, 0)
		responses.ResponseError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"erro ao realizar login",
		)
		return
	}

	response := dto.LoginResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		AvatarURL:       user.AvatarURL,
		Token:           token,
		IsPlatformAdmin: user.IsPlatformAdmin,
	}

	w.Header().Set("Set-Cookie", fmt.Sprintf(
		"access_token=%s; HttpOnly; %sSameSite=Lax; Path=/",
		response.Token,
		condicional("Secure; ", h.secureCookie),
	))

	responses.JSON(w, http.StatusOK, response)
}

// decodeLoginBody valida Content-Type, limita o corpo a 1 MiB, rejeita campos
// desconhecidos e dados extras. Devolve false e já escreveu a resposta de erro.
func decodeLoginBody(w http.ResponseWriter, r *http.Request, out any) bool {
	mediType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediType != "application/json" {
		responses.ResponseError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"o Content-Type deve ser application/json",
		)
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "request_too_large",
				"o corpo da requisicao excede o limite de 1 MiB")
			return false
		}
		responses.ResponseError(w, http.StatusBadRequest, "invalid_request",
			"corpo da requisicao invalido")
		return false
	}

	var trash any
	if err := decoder.Decode(&trash); !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "request_too_large",
				"o corpo da requisicao excede o limite de 1 MiB")
			return false
		}
		responses.ResponseError(w, http.StatusBadRequest, "invalid_json",
			"corpo da requisicao invalido ou contendo dados adicionais")
		return false
	}
	return true
}

// ipDaRequisicao pega o IP do peer (sem confiar em X-Forwarded-For). Serve
// so para registrar o historico de tentativas em login_attempts.
func ipDaRequisicao(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// condicional devolve o prefixo apenas quando a condicao e verdadeira.
// Usado para incluir o atributo Secure no cookie apenas em ambiente com HTTPS.
func condicional(prefixo string, condicao bool) string {
	if condicao {
		return prefixo
	}
	return ""
}

// LoginGoogle inicia o fluxo OAuth2 do Google.
// Gera um state aleatório (proteção CSRF), guarda tipo/voltar em cookies
// HttpOnly e redireciona para a tela de consentimento do Google.
func (h *LoginHandler) LoginGoogle(w http.ResponseWriter, r *http.Request) {
	if h.cfg.GoogleClientID == "" || h.cfg.GoogleClientSecret == "" || h.cfg.GoogleRedirectURI == "" {
		responses.ResponseError(
			w,
			http.StatusServiceUnavailable,
			"google_not_configured",
			"login com Google nao configurado no servidor",
		)
		return
	}

	tipo := r.URL.Query().Get("tipo")
	if tipo != "cliente" && tipo != "lojista" {
		tipo = "cliente"
	}

	voltar := rotaSeguraDeRetorno(r.URL.Query().Get("voltar"), tipo)

	state, err := gerarStateOAuth()
	if err != nil {
		shared.LogErroInterno(r.Context(), "users.google_state", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro ao iniciar login com Google")
		return
	}

	estadosOAuth.emitir(state, time.Duration(googleOAuthCookieTTL)*time.Second)

	mesmoSite := http.SameSiteLaxMode
	http.SetCookie(w, &http.Cookie{
		Name: "google_oauth_state", Value: state, Path: "/",
		HttpOnly: true, Secure: h.secureCookie, SameSite: mesmoSite, MaxAge: googleOAuthCookieTTL,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "google_oauth_tipo", Value: tipo, Path: "/",
		HttpOnly: true, Secure: h.secureCookie, SameSite: mesmoSite, MaxAge: googleOAuthCookieTTL,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "google_oauth_voltar", Value: url.QueryEscape(voltar), Path: "/",
		HttpOnly: true, Secure: h.secureCookie, SameSite: mesmoSite, MaxAge: googleOAuthCookieTTL,
	})

	params := url.Values{
		"response_type": {"code"},
		"client_id":     {h.cfg.GoogleClientID},
		"redirect_uri":  {h.cfg.GoogleRedirectURI},
		"scope":         {"openid email profile"},
		"state":         {state},
		"access_type":   {"offline"},
		"prompt":        {"select_account"},
	}

	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+params.Encode(), http.StatusFound)
}

// LoginGoogleCallback finaliza o fluxo OAuth2 do Google. O Google devolve
// GET /api/v1/auth/google/callback?code=...&state=...; valida o state,
// troca o code pelo access token, lê o perfil e emite o JWT próprio.
// Ao final, redireciona para o front com o cookie access_token já definido
// (o main.tsx do front chama verificarSessao() ao carregar).
func (h *LoginHandler) LoginGoogleCallback(w http.ResponseWriter, r *http.Request) {
	h.limparCookiesOAuth(w)

	cookieState, errState := r.Cookie("google_oauth_state")
	estado := r.URL.Query().Get("state")
	if errState != nil ||
		len(estado) != len(cookieState.Value) ||
		subtle.ConstantTimeCompare([]byte(estado), []byte(cookieState.Value)) != 1 ||
		!estadosOAuth.consumir(estado) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_state", "state invalido ou ausente (protecao CSRF falhou)")
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		if erroGoogle := r.URL.Query().Get("error"); erroGoogle != "" {
			responses.ResponseError(w, http.StatusBadRequest, "google_denied", "autorizacao do Google nao concedida")
			return
		}
		responses.ResponseError(w, http.StatusBadRequest, "missing_code", "codigo de autorizacao do Google nao fornecido")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	accessToken, err := exchangeGoogleCodeForToken(ctx, code, h.cfg)
	if err != nil {
		shared.LogErroInterno(ctx, "users.google_token", err, 0)
		responses.ResponseError(w, http.StatusBadGateway, "google_token_error", "falha ao autorizar com o Google")
		return
	}

	info, err := fetchGoogleUserInfo(ctx, accessToken)
	if err != nil {
		shared.LogErroInterno(ctx, "users.google_userinfo", err, 0)
		responses.ResponseError(w, http.StatusBadGateway, "google_userinfo_error", "falha ao ler perfil do Google")
		return
	}
	if !info.VerifiedEmail || info.Email == "" {
		responses.ResponseError(w, http.StatusUnauthorized, "email_not_verified", "e-mail do Google nao verificado")
		return
	}

	user, token, err := h.loginUseCase.LoginGoogle(ctx, info.Email, info.Name, info.Picture)
	if err != nil {
		if errors.Is(err, logindomain.ErrInactiveUser) {
			responses.ResponseError(w, http.StatusUnauthorized, "inactive_user", "usuario inativo")
			return
		}
		shared.LogErroInterno(ctx, "users.google_login", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro ao realizar login")
		return
	}

	w.Header().Set("Set-Cookie", fmt.Sprintf(
		"access_token=%s; HttpOnly; %sSameSite=Lax; Path=/",
		token,
		condicional("Secure; ", h.secureCookie),
	))

	voltar := "/"
	// Verifica se usuário precisa completar perfil (telefone)
	if user.Phone == "" {
		// Define cookie para indicar que precisa completar perfil
		h.definirCookieOnboarding(w, false)
		voltar = "/perfil?onboarding=true"
	} else {
		voltar = "/"
	}
	if cookieVoltar, err := r.Cookie("google_oauth_voltar"); err == nil {
		if decodificado, err := url.QueryUnescape(cookieVoltar.Value); err == nil {
			voltar = rotaSeguraDeRetorno(decodificado, "")
		}
	}

	http.Redirect(w, r, strings.TrimRight(h.cfg.FrontURL, "/")+voltar, http.StatusFound)
}

// rotaSeguraDeRetorno impede open redirect: aceita somente caminhos locais
// começando com "/" (nunca "//" nem "\\").
func rotaSeguraDeRetorno(voltar, tipo string) string {
	if voltar != "" &&
		strings.HasPrefix(voltar, "/") &&
		!strings.HasPrefix(voltar, "//") &&
		!strings.Contains(voltar, "\\") &&
		!strings.ContainsAny(voltar, "\r\n") {
		return voltar
	}
	if tipo == "lojista" {
		return "/painel"
	}
	return "/"
}

func (h *LoginHandler) limparCookiesOAuth(w http.ResponseWriter) {
	for _, nome := range []string{"google_oauth_state", "google_oauth_tipo", "google_oauth_voltar"} {
		http.SetCookie(w, &http.Cookie{
			Name: nome, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: h.secureCookie, SameSite: http.SameSiteLaxMode,
		})
	}
}

func gerarStateOAuth() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func exchangeGoogleCodeForToken(ctx context.Context, code string, cfg *config.Config) (string, error) {
	body := url.Values{
		"client_id":     {cfg.GoogleClientID},
		"client_secret": {cfg.GoogleClientSecret},
		"code":          {code},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {cfg.GoogleRedirectURI},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(body.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	resposta, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("google token status %d", resp.StatusCode)
	}

	var resultado struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(resposta, &resultado); err != nil {
		return "", err
	}
	if resultado.AccessToken == "" {
		return "", errors.New("google token vazio")
	}
	return resultado.AccessToken, nil
}

func fetchGoogleUserInfo(ctx context.Context, accessToken string) (*googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo status %d", resp.StatusCode)
	}

	var info googleUserInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

type googleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// definirCookieOnboarding define um cookie indicando se o usuário precisa
// completar o perfil (telefone). true = precisa completar, false = já completou.
func (h *LoginHandler) definirCookieOnboarding(w http.ResponseWriter, completar bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     "profile_onboarding",
		Value:    strconv.FormatBool(completar),
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400, // 24 hours
	})
}

// limparCookieOnboarding remove o cookie de onboarding.
func (h *LoginHandler) limparCookieOnboarding(w http.ResponseWriter) {
	h.definirCookieOnboarding(w, true)
}
