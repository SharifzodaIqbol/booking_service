package http

import (
	"booking_service/internal/domain"
	"context"
	"encoding/json"
	"net/http"
)

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Неправильный метод", http.StatusMethodNotAllowed)
		return
	}
	var req domain.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неправильный формат JSON", http.StatusBadRequest)
		return
	}
	event := domain.Event{
		Title:       req.Title,
		Description: req.Description,
		DateEvent:   req.DateEvent,
		Amount:      req.Amount,
	}
	if err := h.eventRepo.Create(context.Background(), event); err != nil {
		http.Error(w, "Ошибка создания мероприятия", http.StatusBadRequest)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
