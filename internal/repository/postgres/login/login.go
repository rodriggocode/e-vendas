package login

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginRepository struct {
	db *pgxpool.Pool
}

func NewLoginRepository(db *pgxpool.Pool) *LoginRepository {
	return &LoginRepository{db: db}
}

func (repo *LoginRepository) Login(ctx context.Context, email string) (domain.User, error) {
	// Login de cliente: somente e-mail. Código de funcionário tem rota própria
	// (LoginByCode) e NUNCA é aceito aqui.
	query := `SELECT id, name, coalesce(email, ''), coalesce(avatar_url, ''), password_hash, active, is_platform_admin
	   FROM users WHERE lower(email) = lower($1)
	`

	var user domain.User

	err := repo.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.AvatarURL,
		&user.PasswordHash,
		&user.Active,
		&user.IsPlatformAdmin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, postgres.ErroDB(ctx, "users.login", err)
	}

	return user, nil
}

// LoginByCode busca o funcionário pelo código de 7 dígitos (migration 000038,
// users.login_code). Usado somente pela rota de login de funcionário.
func (repo *LoginRepository) LoginByCode(ctx context.Context, code string) (domain.User, error) {
	query := `SELECT id, name, coalesce(email, ''), coalesce(avatar_url, ''), password_hash, active, is_platform_admin
	   FROM users WHERE login_code = $1
	`

	var user domain.User

	err := repo.db.QueryRow(ctx, query, code).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.AvatarURL,
		&user.PasswordHash,
		&user.Active,
		&user.IsPlatformAdmin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, postgres.ErroDB(ctx, "users.login_by_code", err)
	}

	return user, nil
}

// LoginByGoogle busca o usuario pelo e-mail verificado pelo Google.
func (repo *LoginRepository) LoginByGoogle(ctx context.Context, email string) (domain.User, error) {
	query := `SELECT id, name, coalesce(email, ''), coalesce(avatar_url, ''), password_hash, active, is_platform_admin
	   FROM users WHERE lower(email) = lower($1)`

	var user domain.User

	err := repo.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.AvatarURL,
		&user.PasswordHash,
		&user.Active,
		&user.IsPlatformAdmin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, postgres.ErroDB(ctx, "users.login_by_google", err)
	}

	return user, nil
}

// CreateGoogleUser cria uma conta para quem entrou via Google com e-mail ainda
// nao cadastrado. A senha e um hash aleatorio (o usuario so entra pelo Google).
func (repo *LoginRepository) CreateGoogleUser(ctx context.Context, name, email, passwordHash, avatarURL string) (domain.User, error) {
	query := `INSERT INTO users (name, email, password_hash, active, email_verified_at, avatar_url)
	   VALUES ($1, lower($2), $3, TRUE, CURRENT_TIMESTAMP, NULLIF($4, ''))
	   RETURNING id, name, email, coalesce(avatar_url, ''), password_hash, active, is_platform_admin`

	var user domain.User
	err := repo.db.QueryRow(ctx, query, name, email, passwordHash, avatarURL).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.AvatarURL,
		&user.PasswordHash,
		&user.Active,
		&user.IsPlatformAdmin,
	)
	if err != nil {
		return domain.User{}, postgres.ErroDB(ctx, "users.create_google", err)
	}
	return user, nil
}

// UpdateAvatar atualiza a foto de perfil do usuario (login Google).
func (repo *LoginRepository) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	_, err := repo.db.Exec(ctx, `UPDATE users SET avatar_url = NULLIF($1, ''), updated_at = CURRENT_TIMESTAMP WHERE id = $2`, avatarURL, userID)
	if err != nil {
		return postgres.ErroDB(ctx, "users.update_avatar", err)
	}
	return nil
}

// CountLoginFailures devolve quantas falhas existem para o hash e o instante
// da ultima (zero se nao houver nenhuma).
func (repo *LoginRepository) CountLoginFailures(ctx context.Context, emailHash string) (int, time.Time, error) {
	var total int
	var ultima *time.Time

	err := repo.db.QueryRow(ctx, `
		SELECT COUNT(*), MAX(attempted_at)
		FROM login_attempts
		WHERE email_hash = $1`, emailHash).Scan(&total, &ultima)
	if err != nil {
		return 0, time.Time{}, postgres.ErroDB(ctx, "users.login_failures_count", err)
	}
	if ultima == nil {
		return total, time.Time{}, nil
	}
	return total, *ultima, nil
}

// RecordLoginFailure grava uma falha de credencial para o hash do e-mail.
// Aproveita para apagar registros vencidos (> 24h) do mesmo e-mail.
func (repo *LoginRepository) RecordLoginFailure(ctx context.Context, emailHash, ip string) error {
	_, err := repo.db.Exec(ctx, `
		INSERT INTO login_attempts (email_hash, ip) VALUES ($1, $2)`,
		emailHash, ip)
	if err != nil {
		return postgres.ErroDB(ctx, "users.login_failure_record", err)
	}
	_, _ = repo.db.Exec(ctx, `
		DELETE FROM login_attempts
		WHERE email_hash = $1
		  AND attempted_at < CURRENT_TIMESTAMP - INTERVAL '24 hours'`, emailHash)
	return nil
}

// ClearLoginFailures zera o contador daquele e-mail (login valido ou
// bloqueio vencido).
func (repo *LoginRepository) ClearLoginFailures(ctx context.Context, emailHash string) error {
	_, err := repo.db.Exec(ctx, `DELETE FROM login_attempts WHERE email_hash = $1`, emailHash)
	if err != nil {
		return postgres.ErroDB(ctx, "users.login_failures_clear", err)
	}
	return nil
}
