package store_users

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"e-vendas/internal/domain"
	sd "e-vendas/internal/domain/store_users"
	"e-vendas/internal/security"
)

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

// Create liga um usuario a uma loja. Cria o usuario se o email nao existir
// ainda, com senha aleatoria (o acesso e feito pelo login por codigo/Google).
// Erro se ja houver vinculo usuario-loja. Todas as queries SÃO parametrizadas.
func (r *Repository) Create(ctx context.Context, su *sd.StoreUser) error {
	segredo := make([]byte, 32)
	if _, err := rand.Read(segredo); err != nil {
		return err
	}
	hash, err := security.HashPassword(hex.EncodeToString(segredo))
	if err != nil {
		return err
	}

	var userID int
	err = r.db.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, active)
		VALUES ($1, lower($2), $3, true)
		ON CONFLICT (lower(email)) DO UPDATE
			SET name = EXCLUDED.name
		RETURNING id
	`, su.Name, su.Email, string(hash)).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &domain.ValidationError{Message: "email ja cadastrado"}
		}
		return err
	}
	su.UserID = userID

	err = r.db.QueryRow(ctx, `
		INSERT INTO store_users (store_id, user_id, role)
		VALUES ($1::uuid, $2, $3)
		RETURNING id
	`, su.StoreID, userID, su.Role).Scan(&su.ID)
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
	rows, err := r.db.Query(ctx, `
		SELECT su.id, su.user_id, su.store_id, su.role,
			u.name, COALESCE(u.email, ''), COALESCE(u.phone, ''),
			u.active,
			su.created_at, su.updated_at
		FROM store_users su
		JOIN users u ON u.id = su.user_id
		WHERE su.store_id = $1::uuid
		ORDER BY su.created_at DESC
	`, storeID)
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
	su := &sd.StoreUser{}
	var createdAt, updatedAt pgtype.Timestamptz
	err := r.db.QueryRow(ctx, `
		SELECT su.id, su.user_id, su.store_id, su.role,
			u.name, COALESCE(u.email, ''), COALESCE(u.phone, ''),
			u.active,
			su.created_at, su.updated_at
		FROM store_users su
		JOIN users u ON u.id = su.user_id
		WHERE su.store_id = $1::uuid AND su.user_id = $2
	`, storeID, userID).Scan(&su.ID, &su.UserID, &su.StoreID, &su.Role,
		&su.Name, &su.Email, &su.Phone, &su.Active, &createdAt, &updatedAt)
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

func contarOwners(ctx context.Context, tx pgx.Tx, storeID string) (int, error) {
	var total int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM store_users
		WHERE store_id = $1::uuid AND role = 'owner'
	`, storeID).Scan(&total)
	return total, err
}

// Update atualiza campos do usuario e/ou da vinculacao usuario-loja.
// Impede rebaixar o ultimo owner da loja.
func (r *Repository) Update(ctx context.Context, storeID string, userID int, updates sd.StoreUserUpdates) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var papelAtual string
	err = tx.QueryRow(ctx, `
		SELECT role FROM store_users
		WHERE store_id = $1::uuid AND user_id = $2
		FOR UPDATE
	`, storeID, userID).Scan(&papelAtual)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}
	if papelAtual == "owner" && updates.Role != nil && *updates.Role != "owner" {
		total, err := contarOwners(ctx, tx, storeID)
		if err != nil {
			return err
		}
		if total <= 1 {
			return &domain.ValidationError{Message: "a loja precisa ter pelo menos um dono"}
		}
	}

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

	_, err = tx.Exec(ctx, `
		UPDATE store_users SET
			role = COALESCE($3, role),
			updated_at = CURRENT_TIMESTAMP
		WHERE store_id = $1::uuid AND user_id = $2
	`, storeID, userID, updates.Role)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// Delete remove o vinculo usuario-loja, protegendo o ultimo owner.
func (r *Repository) Delete(ctx context.Context, storeID string, userID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var papelAtual string
	err = tx.QueryRow(ctx, `
		SELECT role FROM store_users
		WHERE store_id = $1::uuid AND user_id = $2
		FOR UPDATE
	`, storeID, userID).Scan(&papelAtual)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}
	if papelAtual == "owner" {
		total, err := contarOwners(ctx, tx, storeID)
		if err != nil {
			return err
		}
		if total <= 1 {
			return &domain.ValidationError{Message: "a loja precisa ter pelo menos um dono"}
		}
	}

	tag, err := tx.Exec(ctx, `
		DELETE FROM store_users
		WHERE store_id = $1::uuid AND user_id = $2
	`, storeID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return tx.Commit(ctx)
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
		WHERE o.store_id = $1::uuid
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
