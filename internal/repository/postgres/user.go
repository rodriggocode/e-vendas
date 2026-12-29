package postgres

import (
	"context"
	"e-vendas/internal/domain"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db}
}

func (repo *UserRepository) CreateUser(ctx context.Context, user domain.User) (int, error) {
	sql := `INSERT INTO users(name, email,phone,password_hash)
		VALUES ($1,$2, $3, $4) RETURNING id
	`

	var phone pgtype.Text
	if user.Phone != "" {
		phone.Valid = true
		phone.String = user.Phone
	}

	var id int

	err := repo.db.QueryRow(ctx, sql, user.Name, user.Email, phone, user.PasswordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return 0, domain.ErrConflict
			case "22001":
				// valor excede o tamanho da coluna: erro de entrada, não interno
				return 0, &domain.ValidationError{Message: "um campo excede o tamanho máximo permitido"}
			}
		}
		return 0, erroDB(ctx, "users.create", err)
	}

	return id, nil
}

func (repo *UserRepository) GetUsers(ctx context.Context) ([]domain.User, error) {
	query := `
    SELECT
        id,
        name,
        email,
        COALESCE(phone, '') AS phone,
        active,
        is_platform_admin,
        email_verified_at,
        created_at,
        updated_at
    FROM users WHERE active = true
`

	rows, err := repo.db.Query(ctx, query)
	if err != nil {
		return nil, erroDB(ctx, "users.get_all", err)
	}

	defer rows.Close()

	users, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[domain.User])
	if err != nil {
		return nil, erroDB(ctx, "users.get_all", err)
	}

	return users, nil
}

func (repo *UserRepository) UpdateUser(ctx context.Context, id int, name, email, phone string) (domain.User, error) {
	sql := `
		UPDATE users 
		SET name = $1, 
		email = $2::text, 
		phone = $3,
		email_verified_at = CASE WHEN lower(email) <> lower($2::text) THEN NULL ELSE email_verified_at END 
		WHERE id = $4 AND active = true
		RETURNING id, name, email, COALESCE(phone, ''), active, is_platform_admin,
			email_verified_at, created_at, updated_at`

	var phoneValue pgtype.Text
	if phone != "" {
		phoneValue.Valid = true
		phoneValue.String = phone
	}

	var user domain.User
	err := repo.db.QueryRow(ctx, sql, name, email, phoneValue, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Phone, &user.Active,
		&user.IsPlatformAdmin, &user.EmailVerifiedAt, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return domain.User{}, domain.ErrConflict
			case "22001":
				return domain.User{}, &domain.ValidationError{Message: "um campo excede o tamanho maximo permitido"}
			}
		}

		return domain.User{}, erroDB(ctx, "users.update", err)
	}

	return user, nil
}

func (repo *UserRepository) IsActiveAdmin(ctx context.Context, id int) (bool, error) {
	var ok bool

	err := repo.db.QueryRow(
		ctx,
		`SELECT active AND is_platform_admin FROM users WHERE id = $1`, id,
	).Scan(&ok)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		return false, erroDB(ctx, "users.is_active_admin", err)
	}

	return ok, nil
}

func (repo *UserRepository) IsActive(ctx context.Context, id int) (bool, error) {
	var active bool

	err := repo.db.QueryRow(ctx, `SELECT active FROM users WHERE id = $1`, id).Scan(&active)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, erroDB(ctx, "users.is_active", err)
	}

	return active, nil
}

func (repo *UserRepository) DeleteUser(ctx context.Context, id int) error {
	sql := `
		UPDATE users
		SET active = false,
		    name = 'Usuário removido',
		    email = 'excluido+' || id::text || '@invalid',
		    phone = NULL,
		    password_hash = '!',
		    is_platform_admin = false,
		    email_verified_at = NULL
		WHERE id = $1 AND active = true`

	tag, err := repo.db.Exec(ctx, sql, id)
	if err != nil {
		return erroDB(ctx, "users.delete", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (repo *UserRepository) UserByID(ctx context.Context, id int) (domain.User, error) {

	sql := `
		SELECT id, name, COALESCE(email, ''), COALESCE(phone, ''),
		COALESCE(avatar_url, ''),
		active, is_platform_admin, email_verified_at,
		created_at, updated_at FROM users WHERE id = $1
	`

	var user domain.User
	err := repo.db.QueryRow(ctx, sql, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.AvatarURL,
		&user.Active,
		&user.IsPlatformAdmin,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}

		return domain.User{}, erroDB(ctx, "users.by_id", err)
	}
	return user, nil
}

func (repo *UserRepository) PasswordHash(ctx context.Context, id int) (string, error) {
	var hash string

	err := repo.db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1 AND active = true`, id).Scan(&hash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrNotFound
		}

		return "", erroDB(ctx, "users.password_hash", err)
	}

	return hash, nil
}

func (repo *UserRepository) PasswordHashByID(ctx context.Context, id int) (string, error) {

	var hash string

	err := repo.db.QueryRow(
		ctx,
		`SELECT password_hash FROM users WHERE id = $1 AND active = true`, id,
	).Scan(&hash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrNotFound
		}

		return "", erroDB(ctx, "users.password_hash_by_id", err)
	}

	return hash, nil
}
