package repository

import (
	"booking_service/internal/domain"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, e domain.Event) error {
	query := `INSERT INTO events (title, description, date_event, amount) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, e.Title, e.Description, e.DateEvent, e.Amount)
	return err
}
