package postgres

import (
	"context"
	"errors"
	"time"

	"e-vendas/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PasswordResetRepository struct {
	db *pgxpool.Pool
}

func NewPasswordResetRepository(db *pgxpool.Pool) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (repo *PasswordResetRepository) CreateResetToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	_, err := repo.db.Exec(ctx, `
		INSERT INTO password_resets (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, tokenHash, expiresAt)
	if err != nil {
		return erroDB(ctx, "password_resets.create", err)
	}
	return nil
}

func (repo *PasswordResetRepository) InvalidateResetTokens(ctx context.Context, userID int) error {
	_, err := repo.db.Exec(ctx, `
		UPDATE password_resets SET used_at = now()
		WHERE user_id = $1 AND used_at IS NULL`, userID)
	if err != nil {
		return erroDB(ctx, "password_resets.invalidate", err)
	}
	return nil
}

func (repo *PasswordResetRepository) ResetPassword(ctx context.Context, tokenHash, passwordHash string) (int, error) {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return 0, erroDB(ctx, "password_resets.reset.begin", err)
	}
	defer tx.Rollback(ctx)

	var userID int
	err = tx.QueryRow(ctx, `
		SELECT user_id FROM password_resets
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		FOR UPDATE`, tokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, erroDB(ctx, "password_resets.reset.lookup", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, userID); err != nil {
		return 0, erroDB(ctx, "password_resets.reset.update_user", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE password_resets SET used_at = now()
		WHERE user_id = $1 AND used_at IS NULL`, userID); err != nil {
		return 0, erroDB(ctx, "password_resets.reset.consume", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, erroDB(ctx, "password_resets.reset.commit", err)
	}
	return userID, nil
}
