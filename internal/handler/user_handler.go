package handler

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"e-vendas/internal/usecase"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
)

type userHandler struct {
	userCase *usecase.UserCase
}

func NewUserHandler(usercase *usecase.UserCase) userHandler {
	return userHandler{
		userCase: usercase,
	}
}

func (us *userHandler) Register(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		responses.ResponseError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type deve ser application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req RegisterRequest

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields()

	err = decoder.Decode(&req)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "request_too_large", "corpo da requisição excede o limite permitido")
			return
		}
		responses.ResponseError(w, http.StatusBadRequest, "invalid_json", "JSON invalido")
		return
	}

	var trash any
	erro := decoder.Decode(&trash)
	if !errors.Is(erro, io.EOF) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_json", "JSON invalido")
		return
	}

	insertedUser, err := us.userCase.CreateUser(r.Context(), req.Name, req.Email, req.Phone, req.Password)
	if err != nil {
		var vErr *domain.ValidationError

		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "e-mail já cadastrado")
			return
		}
		logErroInterno(r.Context(), "users.create", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	resp := RegisterResponse{
		ID:    insertedUser.ID,
		Name:  insertedUser.Name,
		Email: insertedUser.Email,
		Phone: insertedUser.Phone,
	}

	responses.JSON(w, http.StatusCreated, resp)
}

func (us *userHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := us.userCase.GetUsers(r.Context())

	if err != nil {
		userID, _ := middleware.UserIDFromContext(r.Context())
		logErroInterno(r.Context(), "users.get_all", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	res := make([]UserResponse, 0, len(users))

	for _, user := range users {
		resp := UserResponse{
			ID:              user.ID,
			Name:            user.Name,
			Email:           user.Email,
			Phone:           user.Phone,
			Active:          user.Active,
			IsPlatformAdmin: user.IsPlatformAdmin,
			EmailVerifiedAt: user.EmailVerifiedAt,
			CreatedAt:       user.CreatedAt,
			UpdatedAt:       user.UpdatedAt,
		}

		res = append(res, resp)
	}

	responses.JSON(w, http.StatusOK, res)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		responses.ResponseError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type deve ser application/json",
		)

		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(
				w,
				http.StatusRequestEntityTooLarge,
				"invalid_json",
				"JSON invalido",
			)

			return false
		}

		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"invalid_json",
			"JSON invalido",
		)

		return false
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"invalid_json",
			"JSON invalido",
		)

		return false
	}

	return true

}

func (us *userHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		responses.ResponseError(
			w,
			http.StatusUnauthorized,
			"unauthorized",
			"token invalido ou ausente",
		)

		return
	}

	var req UpdateProfileRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	user, err := us.userCase.UpdateUser(r.Context(), id, req.Name, req.Email, req.Phone, req.CurrentPassword)

	if err != nil {
		var vErr *domain.ValidationError

		switch {
		case errors.As(err, &vErr):
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
		case errors.Is(err, domain.ErrConflict):
			responses.ResponseError(w, http.StatusConflict, "conflict", "e-mail já cadastrado")
		case errors.Is(err, domain.ErrNotFound):
			responses.ResponseError(w, http.StatusNotFound, "not_found", "usuário não encontrado")
		case errors.Is(err, usecase.ErrInvalidCredentials):
			responses.ResponseError(w, http.StatusForbidden, "invalid_password", "senha atual incorreta")
		default:
			logErroInterno(r.Context(), "users.update", err, id)
			responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		}
		return
	}

	responses.JSON(w, http.StatusOK, UserResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		Phone:           user.Phone,
		Active:          user.Active,
		IsPlatformAdmin: user.IsPlatformAdmin,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	})
}

func (us *userHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		responses.ResponseError(
			w,
			http.StatusUnauthorized,
			"unauthorized",
			"token invalido ou ausente",
		)

		return
	}

	var req DeleAccountRequest

	if !decodeJSON(w, r, &req) {
		return
	}

	err := us.userCase.DeleteUser(r.Context(), id, req.Password)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			responses.ResponseError(
				w,
				http.StatusForbidden,
				"invalid_password",
				"senha incorreta",
			)
			return
		}

		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(
				w,
				http.StatusNotFound,
				"not_found",
				"usuário não encontrado",
			)
			return
		}

		logErroInterno(r.Context(), "users.delete", err, id)
		responses.ResponseError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"erro interno",
		)

		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (us *userHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		responses.ResponseError(
			w,
			http.StatusUnauthorized,
			"unauthorized",
			"token invalido ou ausente",
		)

		return
	}

	user, err := us.userCase.UserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(
				w,
				http.StatusNotFound,
				"not_found",
				"usuario nao encontrado",
			)
			return
		}

		logErroInterno(r.Context(), "users.get_me", err, id)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")

		return
	}

	if !user.Active {
		responses.ResponseError(
			w,
			http.StatusNotFound,
			"not_found",
			"usuario nao encontrado",
		)
		return
	}

	responses.JSON(w, http.StatusOK, UserResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		Phone:           user.Phone,
		Active:          user.Active,
		IsPlatformAdmin: user.IsPlatformAdmin,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	})
}

func (us *userHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_id", "id inválido")
		return
	}

	user, err := us.userCase.UserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "usuário não encontrado")
			return
		}

		logErroInterno(r.Context(), "users.get_by_id", err, id)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, UserResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		Phone:           user.Phone,
		Active:          user.Active,
		IsPlatformAdmin: user.IsPlatformAdmin,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	})
}
