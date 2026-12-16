package admin

import "context"

type Repository interface {
	// GetOverview devolve os contadores agregados da plataforma.
	GetOverview(ctx context.Context) (*Overview, error)
}
