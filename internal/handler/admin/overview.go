package admin

import (
	"net/http"

	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	adminCase "e-vendas/internal/usecase/admin"
)

type adminHandler struct {
	adminCase *adminCase.AdminUseCase
}

func NewAdminHandler(adminCase *adminCase.AdminUseCase) adminHandler {
	return adminHandler{adminCase: adminCase}
}

// GetOverview (GET /api/v1/admin/overview): so admin da plataforma
// (RequireAdmin na rota). Resposta no formato combinado com o front:
//
//	{"stores":{"pending":n,"active":n,"suspended":n,"rejected":n,"total":n},
//	 "categories":{"active":n,"total":n},
//	 "products":{"total":n},"orders":{"total":n},"users":{"total":n}}
func (h *adminHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	overview, err := h.adminCase.GetOverview(r.Context())
	if err != nil {
		shared.LogErroInterno(r.Context(), "admin.overview", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, overview)
}
