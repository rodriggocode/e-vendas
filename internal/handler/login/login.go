package login

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"strconv"

	logindomain "e-vendas/internal/domain/login"
	"e-vendas/internal/handler/login/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
	loginusecase "e-vendas/internal/usecase/login"
)

type LoginHandler struct {
	loginUseCase *loginusecase.LoginUseCase
	secureCookie bool
}

func NewLoginHandler(loginUsecase *loginusecase.LoginUseCase, secureCookie bool) *LoginHandler {
	return &LoginHandler{loginUseCase: loginUsecase, secureCookie: secureCookie}
}

func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	mediType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediType != "application/json" {
		responses.ResponseError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"o Content-Type deve ser application/json",
		)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request dto.LoginRequest

	err = decoder.Decode(&request)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "request_too_large",
				"o corpo da requisição excede o limite de 1 MiB")
			return
		}

		responses.ResponseError(w, http.StatusBadRequest, "invalid_request",
			"corpo da requisição inválido")
		return
	}

	var trash any
	err = decoder.Decode(&trash)
	if !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(
				w,
				http.StatusRequestEntityTooLarge,
				"request_too_large",
				"o corpo da requisicao excede o limite de 1 MiB",
			)
			return
		}
		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"invalid_json",
			"corpo da requisicao invalido ou contendo dados adicionais",
		)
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

		shared.LogErroInterno(r.Context(), "users.login", err, 0)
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
