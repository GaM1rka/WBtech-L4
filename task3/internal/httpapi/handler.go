package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

const dateLayout = "2006-01-02"

type Service interface {
	CreateEvent(input calendar.CreateInput) (calendar.Event, error)
	UpdateEvent(input calendar.UpdateInput) (calendar.Event, error)
	DeleteEvent(userID, id int64) error
	EventsForDay(userID int64, date time.Time) ([]calendar.Event, error)
	EventsForWeek(userID int64, date time.Time) ([]calendar.Event, error)
	EventsForMonth(userID int64, date time.Time) ([]calendar.Event, error)
}

type Logger interface {
	Log(message string)
}

type ReminderQueue interface {
	Enqueue(event calendar.Event) bool
}

type Handler struct {
	service  Service
	logger   Logger
	reminder ReminderQueue
}

func NewRouter(service Service, logger Logger) http.Handler {
	return NewRouterWithReminder(service, logger, nil)
}

func NewRouterWithReminder(service Service, logger Logger, reminder ReminderQueue) http.Handler {
	handler := &Handler{service: service, logger: logger, reminder: reminder}

	mux := http.NewServeMux()
	mux.HandleFunc("/create_event", handler.CreateEvent)
	mux.HandleFunc("/update_event", handler.UpdateEvent)
	mux.HandleFunc("/delete_event", handler.DeleteEvent)
	mux.HandleFunc("/events_for_day", handler.EventsForDay)
	mux.HandleFunc("/events_for_week", handler.EventsForWeek)
	mux.HandleFunc("/events_for_month", handler.EventsForMonth)

	return handler.loggingMiddleware(mux)
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}

	req, err := parseEventRequest(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	date, reminderAt, err := parseEventTimes(req)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	event, err := h.service.CreateEvent(calendar.CreateInput{
		UserID:     req.UserID,
		Date:       date,
		Text:       req.Text,
		ReminderAt: reminderAt,
	})
	if err != nil {
		errorResponse(w, statusForError(err), err)
		return
	}
	h.enqueueReminder(event)

	resultResponse(w, http.StatusOK, map[string]any{
		"message": "event created",
		"event":   newEventResponse(event),
	})
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}

	req, err := parseEventRequest(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	date, reminderAt, err := parseEventTimes(req)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	event, err := h.service.UpdateEvent(calendar.UpdateInput{
		ID:         req.ID,
		UserID:     req.UserID,
		Date:       date,
		Text:       req.Text,
		ReminderAt: reminderAt,
	})
	if err != nil {
		errorResponse(w, statusForError(err), err)
		return
	}
	h.enqueueReminder(event)

	resultResponse(w, http.StatusOK, map[string]any{
		"message": "event updated",
		"event":   newEventResponse(event),
	})
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}

	req, err := parseEventRequest(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err := h.service.DeleteEvent(req.UserID, req.ID); err != nil {
		errorResponse(w, statusForError(err), err)
		return
	}

	resultResponse(w, http.StatusOK, "event deleted")
}

func (h *Handler) EventsForDay(w http.ResponseWriter, r *http.Request) {
	h.eventsForPeriod(w, r, h.service.EventsForDay)
}

func (h *Handler) EventsForWeek(w http.ResponseWriter, r *http.Request) {
	h.eventsForPeriod(w, r, h.service.EventsForWeek)
}

func (h *Handler) EventsForMonth(w http.ResponseWriter, r *http.Request) {
	h.eventsForPeriod(w, r, h.service.EventsForMonth)
}

func (h *Handler) eventsForPeriod(
	w http.ResponseWriter,
	r *http.Request,
	query func(userID int64, date time.Time) ([]calendar.Event, error),
) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}

	userID, err := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		errorResponse(w, http.StatusBadRequest, calendar.ErrBadRequest)
		return
	}

	date, err := parseDate(r.URL.Query().Get("date"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, err)
		return
	}

	events, err := query(userID, date)
	if err != nil {
		errorResponse(w, statusForError(err), err)
		return
	}

	resultResponse(w, http.StatusOK, newEventListResponse(events))
}

func parseEventRequest(r *http.Request) (eventRequest, error) {
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		return parseJSONEventRequest(r.Body)
	}
	return parseFormEventRequest(r)
}

func parseJSONEventRequest(body io.Reader) (eventRequest, error) {
	var req eventRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return eventRequest{}, err
	}
	return req, nil
}

func parseFormEventRequest(r *http.Request) (eventRequest, error) {
	if err := r.ParseForm(); err != nil {
		return eventRequest{}, err
	}

	req := eventRequest{
		Date:       r.FormValue("date"),
		Text:       r.FormValue("event"),
		ReminderAt: r.FormValue("reminder_at"),
	}

	if value := r.FormValue("id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return eventRequest{}, fmt.Errorf("invalid id")
		}
		req.ID = id
	}
	if value := r.FormValue("user_id"); value != "" {
		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return eventRequest{}, fmt.Errorf("invalid user_id")
		}
		req.UserID = userID
	}

	return req, nil
}

func parseEventTimes(req eventRequest) (time.Time, *time.Time, error) {
	date, err := parseDate(req.Date)
	if err != nil {
		return time.Time{}, nil, err
	}

	var reminderAt *time.Time
	if req.ReminderAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.ReminderAt)
		if err != nil {
			return time.Time{}, nil, fmt.Errorf("invalid reminder_at")
		}
		reminderAt = &parsed
	}

	return date, reminderAt, nil
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, calendar.ErrInvalidDate
	}

	date, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, calendar.ErrInvalidDate
	}
	return date, nil
}

func allowMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}

	w.Header().Set("Allow", method)
	errorResponse(w, http.StatusBadRequest, fmt.Errorf("method %s is not allowed", r.Method))
	return false
}

func resultResponse(w http.ResponseWriter, status int, result any) {
	writeJSON(w, status, map[string]any{"result": result})
}

func errorResponse(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, calendar.ErrBadRequest), errors.Is(err, calendar.ErrInvalidDate):
		return http.StatusBadRequest
	case errors.Is(err, calendar.ErrEventNotFound):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func (h *Handler) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if h.logger != nil {
			h.logger.Log(fmt.Sprintf("%s %s %s", r.Method, r.URL.String(), time.Since(start)))
		}
	})
}

func (h *Handler) enqueueReminder(event calendar.Event) {
	if h.reminder == nil || event.ReminderAt == nil {
		return
	}
	if ok := h.reminder.Enqueue(event); !ok && h.logger != nil {
		h.logger.Log(fmt.Sprintf("reminder queue is full: event_id=%d", event.ID))
	}
}
