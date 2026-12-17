package usecase

import "errors"

// Sentinelas usadas pelo perfil (atualizar e excluir conta), que tambem
// reaproveitam a verificacao de senha.
var (
	ErrInvalidCredentials = errors.New("email ou senha invalidos")
	ErrInactiveUser       = errors.New("usuario invativo")
)
