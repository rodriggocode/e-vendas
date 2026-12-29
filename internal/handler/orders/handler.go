package orders

import (
	"errors"
	"net/http"
	"strconv"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	eorder "e-vendas/internal/repository/postgres/orders"
	"e-vendas/internal/responses"
	orderCase "e-vendas/internal/usecase/orders"
)

type orderHandler struct {
	orderCase     *orderCase.OrderUseCase
	repo          eorder.OrderRepository
	sellerChecker middleware.StoreMemberChecker
	uploadDir     string
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	// Posições dos hífens: 8-4-4-12-36
	if s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if c < '0' || (c > '9' && c < 'A') || (c > 'F' && c < 'a') || c > 'f' {
			return false
		}
	}
	return true
}

// atoiOuPadrao retorna o valor inteiro de uma string, ou o valor padrão se inválido.
func atoiOuPadrao(s string, padrao int) int {
	if s == "" {
		return padrao
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return padrao
	}
	return n
}

func NewOrderHandler(orderCase *orderCase.OrderUseCase, repo *eorder.OrderRepository, sellerChecker middleware.StoreMemberChecker, uploadDir string) orderHandler {
	return orderHandler{orderCase: orderCase, repo: *repo, sellerChecker: sellerChecker, uploadDir: uploadDir}
}

// respondErr classifica o erro do usecase/repositorio como os demais
// handlers do projeto: validacao vira 422 com a mensagem do dominio,
// nao-encontrado 404, conflito 409, proibido 403 e so falha interna
// (banco/contexto) vira 500 generico, logado sem vazar o erro bruto.
// Sem isso, um pedido rejeitado por regra de negocio (ex.: forma de
// pagamento que a loja nao aceita) saia como 500 no log e na tela.
func (h *orderHandler) respondErr(w http.ResponseWriter, r *http.Request, op string, userID int, err error) {
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "nao encontrado")
		return
	}
	if errors.Is(err, domain.ErrConflict) {
		responses.ResponseError(w, http.StatusConflict, "conflict", "conflito")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
		return
	}
	shared.LogErroInterno(r.Context(), op, err, userID)
	responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
}
