package store_users

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"e-vendas/internal/domain"
	"e-vendas/internal/security"
	 sd "e-vendas/internal/domain/store_users"
)

var dbg = os.Getenv("DB_DEBUG") == "1"

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Membership devolve o papel do usuario na loja ("" quando nao e membro) e
// se a loja existe.
func (r *Repository) Membership(ctx context.Context, userID int, storeID string) (role string, storeExists bool, err error) {
	var existe bool
	var papel pgtype.Text
	err = r.db.QueryRow(ctx, `
		SELECT s.id IS NOT NULL, su.role
		FROM stores s
		LEFT JOIN store_users su ON su.store_id = s.id AND su.user_id = $2
		WHERE s.id = $1::uuid
	`, storeID, userID).Scan(&existe, &papel)
	if err != nil {
		return "", false, err
	}
	storeExists = existe
	if !papel.Valid {
		return "", true, nil
	}
	return papel.String, true, nil
}

// Create liga um usuario a uma loja como staff. Cria o usuario se o email
// nao existir ainda. Erro se ja houver vinculo usuario-loja.
func (r *Repository) Create(ctx context.Context, su *sd.StoreUser) error {
	hash, err := security.HashPassword("vendedor-tmp")
	if err != nil {
		return err
	}
	// INSERT INTO users
	queryUsers := fmt.Sprintf(`
		INSERT INTO users (name, email, password_hash, active)
		VALUES ('%s', '%s', '%s', true)
		ON CONFLICT (lower(email)) DO UPDATE
			SET name = EXCLUDED.name
		RETURNING id
	`, su.Name, su.Email, hash)
	if dbg {
		fmt.Fprintf(os.Stderr, "DEBUG Create users query: %s\n", queryUsers)
	}
	var userID int
	err = r.db.QueryRow(ctx, queryUsers).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &domain.ValidationError{Message: "email ja cadastrado"}
		}
		return err
	}
	su.UserID = userID

	// INSERT INTO store_users
	queryStoreUser := fmt.Sprintf(`
		INSERT INTO store_users (store_id, user_id, role)
		VALUES ('%s', %d, 'staff')
		RETURNING id
	`, su.StoreID, userID)
	if dbg {
		fmt.Fprintf(os.Stderr, "DEBUG Create store_user query: %s\n", queryStoreUser)
	}
	err = r.db.QueryRow(ctx, queryStoreUser).Scan(&su.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &domain.ValidationError{Message: "usuario ja e membro desta loja"}
		}
		return err
	}
	return nil
}

// List devolve todos os membros de uma loja com dados do usuario.
func (r *Repository) List(ctx context.Context, storeID string) ([]sd.StoreUser, error) {
	query := fmt.Sprintf(`
		SELECT su.id, su.user_id, su.store_id, su.role,
			u.name, u.email, u.phone, u.active,
			su.created_at, su.updated_at
		FROM store_users su
		JOIN users u ON u.id = su.user_id
		WHERE su.store_id = '%s'
		ORDER BY su.created_at DESC
	`, storeID)
	if dbg {
		fmt.Fprintf(os.Stderr, "DEBUG List query: %s\n", query)
	}
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []sd.StoreUser
	for rows.Next() {
		su := &sd.StoreUser{}
		var createdAt, updatedAt pgtype.Timestamptz
		err := rows.Scan(&su.ID, &su.UserID, &su.StoreID, &su.Role,
			&su.Name, &su.Email, &su.Phone, &su.Active,
			&createdAt, &updatedAt)
		if err != nil {
			return nil, err
		}
		if createdAt.Valid {
			su.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			su.UpdatedAt = updatedAt.Time
		}
		out = append(out, *su)
	}
	return out, rows.Err()
}

// Get devolve um membro especifico da loja.
func (r *Repository) Get(ctx context.Context, storeID string, userID int) (*sd.StoreUser, error) {
	query := fmt.Sprintf(`
		SELECT su.id, su.user_id, su.store_id, su.role,
			u.name, u.email, u.phone, u.active,
			su.created_at, su.updated_at
		FROM store_users su
		JOIN users u ON u.id = su.user_id
		WHERE su.store_id = '%s' AND su.user_id = %d
	`, storeID, userID)
	if dbg {
		fmt.Fprintf(os.Stderr, "DEBUG Get query: %s\n", query)
	}
	rows := r.db.QueryRow(ctx, query)
	su := &sd.StoreUser{}
	var createdAt, updatedAt pgtype.Timestamptz
	err := rows.Scan(&su.ID, &su.UserID, &su.StoreID, &su.Role,
		&su.Name, &su.Email, &su.Phone, &su.Active,
		&createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if createdAt.Valid {
		su.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		su.UpdatedAt = updatedAt.Time
	}
	return su, nil
}

// Update atualiza campos do usuario e/ou da vinculacao usuario-loja.
func (r *Repository) Update(ctx context.Context, storeID string, userID int, updates sd.StoreUserUpdates) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Atualiza dados do usuario (users). Campos nil ficam inalterados.
	_, err = tx.Exec(ctx, `
		UPDATE users SET
			name = COALESCE($2, name),
			phone = COALESCE($3, phone),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, userID, updates.Name, updates.Phone)
	if err != nil {
		return err
	}

	// Atualiza papel/ativo da vinculacao (store_users).
	_, err = tx.Exec(ctx, `
		UPDATE store_users SET
			role = COALESCE($3, role),
			active = COALESCE($4, active),
			updated_at = CURRENT_TIMESTAMP
		WHERE store_id = $1 AND user_id = $2
	`, storeID, userID, updates.Role, updates.Active)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// Delete remove o vinculo usuario-loja.
func (r *Repository) Delete(ctx context.Context, storeID string, userID int) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM store_users
		WHERE store_id = $1 AND user_id = $2
	`, storeID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SalesReport agrega vendas pagas por vendedor da loja no periodo [from, to).
func (r *Repository) SalesReport(ctx context.Context, storeID string, from, to time.Time) ([]sd.SalesReportItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			u.id,
			u.name,
			to_char(o.created_at AT TIME ZONE 'UTC', 'YYYY-MM') AS period,
			COALESCE(SUM(o.total_cents), 0) AS total_cents,
			COUNT(*) AS count
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE o.store_id = $1
		  AND o.user_id IS NOT NULL
		  AND o.payment_status = 'paid'
		  AND o.created_at >= $2
		  AND o.created_at < $3
		GROUP BY u.id, u.name, period
		ORDER BY period DESC, u.name
	`, storeID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []sd.SalesReportItem
	for rows.Next() {
		var item sd.SalesReportItem
		var period string
		err := rows.Scan(&item.UserID, &item.Name, &period, &item.TotalCents, &item.Count)
		if err != nil {
			return nil, err
		}
		item.Period = period
		out = append(out, item)
	}
	return out, rows.Err()
}
