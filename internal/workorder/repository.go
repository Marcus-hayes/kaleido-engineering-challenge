package workorder

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, tx pgx.Tx, order *WorkOrder) error
	Get(ctx context.Context, id uuid.UUID) (*WorkOrder, error)
	GetForUpdate(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*WorkOrder, error)
	List(ctx context.Context) ([]WorkOrder, error)
	Update(ctx context.Context, tx pgx.Tx, order *WorkOrder) error
}

var ErrNotFound = errors.New("work order not found")

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*WorkOrder, error) {
	query := `
        SELECT
            id,
            property_address,
            title,
            description,
            category,
            priority,
            status,
            assignee_id,
            created_at,
            updated_at,
			token_id
        FROM work_orders
        WHERE id = $1
    `

	var order WorkOrder
	var tokenID pgtype.Numeric
	err := r.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.PropertyAddress,
		&order.Title,
		&order.Description,
		&order.Category,
		&order.Priority,
		&order.Status,
		&order.AssigneeID,
		&order.CreatedAt,
		&order.UpdatedAt,
		&tokenID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get work order: %w", err)
	}
	order.TokenID = new(big.Int).Set(tokenID.Int)
	return &order, nil
}

func (r *PostgresRepository) GetForUpdate(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*WorkOrder, error) {
	query := `
        SELECT
            id,
            property_address,
            title,
            description,
            category,
            priority,
            status,
            assignee_id,
            created_at,
            updated_at,
			token_id
        FROM work_orders
        WHERE id = $1
    `

	var order WorkOrder
	var tokenID *string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.PropertyAddress,
		&order.Title,
		&order.Description,
		&order.Category,
		&order.Priority,
		&order.Status,
		&order.AssigneeID,
		&order.CreatedAt,
		&order.UpdatedAt,
		&tokenID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get work order for update: %w", err)
	}
	order.TokenID = new(big.Int)
	if _, ok := order.TokenID.SetString(*tokenID, 10); !ok {
		return nil, fmt.Errorf("invalid NFT token ID: %s", *tokenID)
	}
	return &order, nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]WorkOrder, error) {
	query := `
        SELECT
            id,
            property_address,
            title,
            description,
            category,
            priority,
            status,
            assignee_id,
            created_at,
            updated_at,
            token_id
        FROM work_orders
        ORDER BY created_at DESC
    `

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list work orders: %w", err)
	}
	defer rows.Close()

	workorders := make([]WorkOrder, 0)

	for rows.Next() {
		var order WorkOrder
		var tokenID pgtype.Numeric

		err := rows.Scan(
			&order.ID,
			&order.PropertyAddress,
			&order.Title,
			&order.Description,
			&order.Category,
			&order.Priority,
			&order.Status,
			&order.AssigneeID,
			&order.CreatedAt,
			&order.UpdatedAt,
			&tokenID,
		)
		if err != nil {
			return nil, fmt.Errorf("scan work order: %w", err)
		}
		order.TokenID = new(big.Int).Set(tokenID.Int)

		workorders = append(workorders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate work orders: %w", err)
	}

	return workorders, nil
}

func (r *PostgresRepository) Create(ctx context.Context, tx pgx.Tx, order *WorkOrder) error {
	query := `
        INSERT INTO work_orders (
            id,
            property_address,
            title,
            description,
            category,
            priority,
            status,
            assignee_id
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING created_at, updated_at
    `
	err := tx.QueryRow(
		ctx,
		query,
		order.ID,
		order.PropertyAddress,
		order.Title,
		order.Description,
		order.Category,
		order.Priority,
		order.Status,
		order.AssigneeID,
	).Scan(
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create work order: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Update(ctx context.Context, tx pgx.Tx, order *WorkOrder) error {
	query := `
        UPDATE work_orders 
		SET
            title = $2,
            description = $3,
            category = $4,
			priority = $5,
			status = $6,
			assignee_id = $7,
			updated_at = NOW()
        WHERE id = $1
    `
	result, err := tx.Exec(
		ctx,
		query,
		order.ID,
		order.Title,
		order.Description,
		order.Category,
		order.Priority,
		order.Status,
		order.AssigneeID,
	)
	if err != nil {
		return fmt.Errorf("update work order: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
