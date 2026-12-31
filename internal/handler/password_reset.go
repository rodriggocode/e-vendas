package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
	"e-vendas/internal/usecase"
)

type PasswordResetHandler struct {
	passwordCase *usecase.PasswordResetUseCase
}

func NewPasswordResetHandler(passwordCase *usecase.PasswordResetUseCase) *PasswordResetHandler {
	return &PasswordResetHandler{passwordCase: passwordCase}
}

func (h *PasswordResetHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req ForgotPasswordRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.passwordCase.ForgotPassword(r.Context(), req.Email); err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}

		// Anti-enumeration: sempre retorna 200 para não revelar se o e-mail existe
		slog.InfoContext(r.Context(), "auth.forgot_password: error, generic response", "email", req.Email, "error", err)
		responses.JSON(w, http.StatusOK, map[string]string{"message": "link de redefinicao enviado"})
		return
	}

	// Resposta generica: sempre 200, inclusive para e-mail inexistente.
	responses.JSON(w, http.StatusOK, map[string]string{"message": "link de redefinicao enviado"})
}

func (h *PasswordResetHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.passwordCase.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "auth.reset_password", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, map[string]string{"message": "senha alterada com sucesso"})
}
