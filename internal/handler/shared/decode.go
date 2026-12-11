package shared

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"e-vendas/internal/responses"
)

// DecodeJSON lê o body JSON pra dst com as regras do projeto:
// Content-Type application/json, limite de 1 MB, sem campo
// desconhecido e um JSON só. Em erro, já responde e retorna false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		responses.ResponseError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type deve ser application/json")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "invalid_json", "JSON invalido")
			return false
		}
		responses.ResponseError(w, http.StatusBadRequest, "invalid_json", "JSON invalido")
		return false
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_json", "JSON invalido")
		return false
	}

	return true
}