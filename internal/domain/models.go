package domain

import "time"

type Event struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DateEvent   time.Time `json:"date_event"`
	Amount      int       `json:"amount"`
}
type CreateEventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DateEvent   time.Time `json:"date_event"`
	Amount      int       `json:"amount"`
}
