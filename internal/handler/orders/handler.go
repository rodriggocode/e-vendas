package orders

import (
	"errors"
	"net/http"
	"strconv"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
	orderCase "e-vendas/internal/usecase/orders"
)

type orderHandler struct {
	orderCase *orderCase.OrderUseCase
}

func NewOrderHandler(orderCase *orderCase.OrderUseCase) orderHandler {
	return orderHandler{orderCase: orderCase}
}

// respondErr traduz os erros do domínio nas respostas do projeto.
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
	shared.LogErroInterno(r.Context(), op, err, userID)
	responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
}

func atoiOuPadrao(s string, padrao int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return padrao
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}
