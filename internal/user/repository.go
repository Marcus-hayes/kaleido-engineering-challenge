package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")

type Repository interface {
	Get(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*User, error)
	List(ctx context.Context) ([]User, error)
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Get(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*User, error) {
	if tx == nil {
		return nil, errors.New("database transaction is required")
	}

	const query = `
		SELECT id, wallet_address
		FROM users
		WHERE id = $1
	`

	var (
		user          User
		walletAddress pgtype.Text
	)

	err := tx.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&walletAddress,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("get user by ID: %w", err)
	}

	if walletAddress.Valid {
		user.WalletAddress = &walletAddress.String
	}

	return &user, nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]User, error) {
	const query = `
		SELECT id, email
		FROM users
		ORDER BY email ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		if err := rows.Scan(&user.ID, &user.Email); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}
