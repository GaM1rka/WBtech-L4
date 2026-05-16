package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

func TestCreateAndEventsForDayJSON(t *testing.T) {
	router, logger := newTestRouter()

	body := strings.NewReader(`{"user_id":1,"date":"2026-05-16","event":"demo"}`)
	req := httptest.NewRequest(http.MethodPost, "/create_event", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/events_for_day?user_id=1&date=2026-05-16", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Result []eventResponse `json:"result"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if len(response.Result) != 1 || response.Result[0].Text != "demo" {
		t.Fatalf("unexpected response: %+v", response)
	}
	if len(logger.messages) == 0 {
		t.Fatal("expected async logger to receive request logs")
	}
}

func TestCreateEventForm(t *testing.T) {
	router, _ := newTestRouter()

	form := url.Values{}
	form.Set("user_id", "2")
	form.Set("date", "2026-05-17")
	form.Set("event", "form event")

	req := httptest.NewRequest(http.MethodPost, "/create_event", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateEventEnqueuesReminder(t *testing.T) {
	logger := &memoryLogger{}
	queue := &memoryReminderQueue{}
	service := calendar.NewServiceWithClock(calendar.NewMemoryStore(), func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})
	router := NewRouterWithReminder(service, logger, queue)

	body := strings.NewReader(`{"user_id":1,"date":"2026-05-16","event":"call","reminder_at":"2026-05-16T12:30:00Z"}`)
	req := httptest.NewRequest(http.MethodPost, "/create_event", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(queue.events) != 1 || queue.events[0].Text != "call" {
		t.Fatalf("expected reminder task, got %+v", queue.events)
	}
}

func TestUpdateAndDeleteEvent(t *testing.T) {
	service := calendar.NewServiceWithClock(calendar.NewMemoryStore(), func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})
	router := NewRouter(service, &memoryLogger{})

	event, err := service.CreateEvent(calendar.CreateInput{
		UserID: 3,
		Date:   time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC),
		Text:   "before",
	})
	if err != nil {
		t.Fatal(err)
	}

	updateBody := strings.NewReader(`{"id":1,"user_id":3,"date":"2026-05-18","event":"after"}`)
	req := httptest.NewRequest(http.MethodPost, "/update_event", updateBody)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	deleteBody := strings.NewReader(`{"id":1,"user_id":3}`)
	req = httptest.NewRequest(http.MethodPost, "/delete_event", deleteBody)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	events, err := service.EventsForDay(3, event.Date)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected event to be deleted, got %+v", events)
	}
}

func TestBusinessErrorStatus(t *testing.T) {
	router, _ := newTestRouter()

	body := strings.NewReader(`{"id":404,"user_id":1}`)
	req := httptest.NewRequest(http.MethodPost, "/delete_event", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestBadDateStatus(t *testing.T) {
	router, _ := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/events_for_day?user_id=1&date=bad-date", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

type memoryLogger struct {
	messages []string
}

func (l *memoryLogger) Log(message string) {
	l.messages = append(l.messages, message)
}

func newTestRouter() (http.Handler, *memoryLogger) {
	logger := &memoryLogger{}
	service := calendar.NewServiceWithClock(calendar.NewMemoryStore(), func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})
	return NewRouter(service, logger), logger
}

type memoryReminderQueue struct {
	events []calendar.Event
}

func (q *memoryReminderQueue) Enqueue(event calendar.Event) bool {
	q.events = append(q.events, event)
	return true
}
