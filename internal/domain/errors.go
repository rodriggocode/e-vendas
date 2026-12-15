package domain

import "errors"

var (
	ErrConflict = errors.New("conflict")
	ErrNotFound = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	// ErrDB indica falha interna de banco já sanitizada: nunca encadeia o
	// erro bruto do driver, que pode conter parâmetros da query nos detalhes.
	ErrDB = errors.New("erro interno de banco de dados")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
