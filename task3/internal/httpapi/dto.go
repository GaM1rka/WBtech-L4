package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

type eventRequest struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id"`
	Date       string `json:"date"`
	Text       string `json:"event"`
	ReminderAt string `json:"reminder_at"`
}

type eventResponse struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	Date       string  `json:"date"`
	Text       string  `json:"event"`
	ReminderAt *string `json:"reminder_at,omitempty"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	ArchivedAt *string `json:"archived_at,omitempty"`
}

func newEventResponse(event calendar.Event) eventResponse {
	response := eventResponse{
		ID:        event.ID,
		UserID:    event.UserID,
		Date:      event.Date.Format(dateLayout),
		Text:      event.Text,
		CreatedAt: event.CreatedAt.Format(time.RFC3339),
		UpdatedAt: event.UpdatedAt.Format(time.RFC3339),
	}
	if event.ReminderAt != nil {
		value := event.ReminderAt.Format(time.RFC3339)
		response.ReminderAt = &value
	}
	if event.ArchivedAt != nil {
		value := event.ArchivedAt.Format(time.RFC3339)
		response.ArchivedAt = &value
	}
	return response
}

func newEventListResponse(events []calendar.Event) []eventResponse {
	response := make([]eventResponse, 0, len(events))
	for _, event := range events {
		response = append(response, newEventResponse(event))
	}
	return response
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
