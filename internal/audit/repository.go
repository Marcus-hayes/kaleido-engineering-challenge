package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	CreateEvent(ctx context.Context, tx pgx.Tx, event Event) error
}

type PostgresRepository struct{}

func NewRepository() *PostgresRepository {
	return &PostgresRepository{}
}

func (r *PostgresRepository) CreateEvent(ctx context.Context, tx pgx.Tx, event Event) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO work_order_events (
            id,
            work_order_id,
            actor_id,
            event_type,
            from_status,
            to_status,
            details
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)
    `,
		event.ID,
		event.WorkOrderID,
		event.ActorID,
		event.EventType,
		event.FromStatus,
		event.ToStatus,
		event.Details,
	)

	if err != nil {
		return fmt.Errorf("insert work order event: %w", err)
	}

	return nil
}
