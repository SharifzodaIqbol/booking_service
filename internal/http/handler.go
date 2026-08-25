package http

import (
	"booking_service/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	eventRepo *repository.EventRepository
	dbPool    *pgxpool.Pool
}

func NewHandler(
	eventRepo *repository.EventRepository,
	dbPool *pgxpool.Pool,
) *Handler {
	return &Handler{
		eventRepo: eventRepo,
		dbPool:    dbPool,
	}
}
