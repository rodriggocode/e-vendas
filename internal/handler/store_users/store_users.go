package store_users

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/store_users/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	storeUserCase "e-vendas/internal/usecase/store_users"
)

type storeUserHandler struct {
	storeUserCase *storeUserCase.UseCase
}

func NewStoreUserHandler(storeUserCase *storeUserCase.UseCase) storeUserHandler {
	return storeUserHandler{storeUserCase: storeUserCase}
}

func (h *storeUserHandler) CreateStoreUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")

	var req dto.CreateStoreUserRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	su, err := h.storeUserCase.Create(r.Context(), storeID, actorID, storeUserCase.CreateInput{
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
		Role:  req.Role,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "store_users.create", err, actorID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusCreated, su)
}

func (h *storeUserHandler) ListStoreUsers(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")
	users, err := h.storeUserCase.List(r.Context(), storeID, actorID)
	if err != nil {
		h.responderListErr(w, r, actorID, err)
		return
	}
	responses.JSON(w, http.StatusOK, users)
}

// responderListErr traduz erro de List/Get de vendedor em resposta HTTP
// (validacao 422, nao encontrado 404, resto 500 logado).
func (h *storeUserHandler) responderListErr(w http.ResponseWriter, r *http.Request, actorID int, err error) {
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "vendedor nao encontrado")
		return
	}
	shared.LogErroInterno(r.Context(), "store_users.list", err, actorID)
	responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
}

func (h *storeUserHandler) GetStoreUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")
	userIDStr := r.PathValue("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil || userID <= 0 {
		responses.ResponseError(w, http.StatusBadRequest, "validation_error", "user_id invalido")
		return
	}

	su, err := h.storeUserCase.Get(r.Context(), storeID, userID, actorID)
	if err != nil {
		h.responderListErr(w, r, actorID, err)
		return
	}
	responses.JSON(w, http.StatusOK, su)
}

func (h *storeUserHandler) UpdateStoreUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")
	userID := parseIntID(r.PathValue("user_id"))
	if userID <= 0 {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_user_id", "user_id invalido")
		return
	}

	var req dto.UpdateStoreUserRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	su, err := h.storeUserCase.Update(r.Context(), storeID, userID, actorID, storeUserCase.UpdateInput{
		Name:   req.Name,
		Phone:  req.Phone,
		Role:   req.Role,
		Active: req.Active,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "vendedor nao encontrado")
			return
		}
		shared.LogErroInterno(r.Context(), "store_users.update", err, actorID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, su)
}

func (h *storeUserHandler) DeleteStoreUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")
	userID := parseIntID(r.PathValue("user_id"))
	if userID <= 0 {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_user_id", "user_id invalido")
		return
	}

	if err := h.storeUserCase.Delete(r.Context(), storeID, userID, actorID); err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "vendedor nao encontrado")
			return
		}
		shared.LogErroInterno(r.Context(), "store_users.delete", err, actorID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusNoContent, nil)
}

func (h *storeUserHandler) SalesReport(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID := r.PathValue("store_id")

	period := r.URL.Query().Get("period")
	from, to, err := parsePeriod(period)
	if err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_period", "periodo invalido (use dia, mes ou ano)")
		return
	}

	report, err := h.storeUserCase.SalesReport(r.Context(), storeID, actorID, from, to)
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "store_users.sales_report", err, actorID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, report)
}

// parseIntID converte um id numerico da URL para int.
func parseIntID(s string) int {
	var n int
	if s == "" {
		return 0
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// parsePeriod devolve o intervalo [from, to) para o período solicitado.
// period vazio ou "mes" => mes atual. "dia" => dia atual. "ano" => ano atual.
func parsePeriod(period string) (time.Time, time.Time, error) {
	now := time.Now()
	loc := time.FixedZone("America/Fortaleza", -3*3600)
	now = now.In(loc)

	switch period {
	case "", "mes":
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		to := from.AddDate(0, 1, 0)
		return from, to, nil
	case "dia":
		from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		to := from.AddDate(0, 0, 1)
		return from, to, nil
	case "ano":
		from := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, loc)
		to := from.AddDate(1, 0, 0)
		return from, to, nil
	default:
		return time.Time{}, time.Time{}, errors.New("periodo invalido")
	}
}
