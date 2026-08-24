package domain

import "time"

type Events struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DateEvent   time.Time `json:"date_event"`
	IsAvailable bool      `json:"is_available"`
	Amount      int       `json:"amount"`
}
