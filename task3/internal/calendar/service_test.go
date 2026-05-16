package calendar

import (
	"errors"
	"testing"
	"time"
)

func TestServiceCreateAndEventsForDay(t *testing.T) {
	service := newTestService()

	event, err := service.CreateEvent(CreateInput{
		UserID: 1,
		Date:   mustDate(2026, 5, 16),
		Text:   "write calendar service",
	})
	if err != nil {
		t.Fatalf("CreateEvent failed: %v", err)
	}
	if event.ID == 0 {
		t.Fatal("expected generated event id")
	}

	events, err := service.EventsForDay(1, mustDate(2026, 5, 16))
	if err != nil {
		t.Fatalf("EventsForDay failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Text != "write calendar service" {
		t.Fatalf("unexpected event text: %q", events[0].Text)
	}
}

func TestServiceUpdateEvent(t *testing.T) {
	service := newTestService()

	event, err := service.CreateEvent(CreateInput{
		UserID: 2,
		Date:   mustDate(2026, 5, 16),
		Text:   "old title",
	})
	if err != nil {
		t.Fatalf("CreateEvent failed: %v", err)
	}

	updated, err := service.UpdateEvent(UpdateInput{
		ID:     event.ID,
		UserID: 2,
		Date:   mustDate(2026, 5, 17),
		Text:   "new title",
	})
	if err != nil {
		t.Fatalf("UpdateEvent failed: %v", err)
	}
	if updated.Text != "new title" {
		t.Fatalf("unexpected updated text: %q", updated.Text)
	}

	events, err := service.EventsForDay(2, mustDate(2026, 5, 17))
	if err != nil {
		t.Fatalf("EventsForDay failed: %v", err)
	}
	if len(events) != 1 || events[0].ID != event.ID {
		t.Fatalf("expected updated event on new date, got %+v", events)
	}
}

func TestServiceDeleteEvent(t *testing.T) {
	service := newTestService()

	event, err := service.CreateEvent(CreateInput{
		UserID: 3,
		Date:   mustDate(2026, 6, 1),
		Text:   "temporary event",
	})
	if err != nil {
		t.Fatalf("CreateEvent failed: %v", err)
	}

	if err := service.DeleteEvent(3, event.ID); err != nil {
		t.Fatalf("DeleteEvent failed: %v", err)
	}

	events, err := service.EventsForDay(3, mustDate(2026, 6, 1))
	if err != nil {
		t.Fatalf("EventsForDay failed: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected empty day after delete, got %+v", events)
	}
}

func TestServiceEventsForWeekAndMonth(t *testing.T) {
	service := newTestService()

	_, _ = service.CreateEvent(CreateInput{UserID: 4, Date: mustDate(2026, 5, 16), Text: "day zero"})
	_, _ = service.CreateEvent(CreateInput{UserID: 4, Date: mustDate(2026, 5, 22), Text: "same week"})
	_, _ = service.CreateEvent(CreateInput{UserID: 4, Date: mustDate(2026, 5, 31), Text: "same month"})
	_, _ = service.CreateEvent(CreateInput{UserID: 4, Date: mustDate(2026, 6, 1), Text: "next month"})

	week, err := service.EventsForWeek(4, mustDate(2026, 5, 16))
	if err != nil {
		t.Fatalf("EventsForWeek failed: %v", err)
	}
	if len(week) != 2 {
		t.Fatalf("expected 2 week events, got %d", len(week))
	}

	month, err := service.EventsForMonth(4, mustDate(2026, 5, 16))
	if err != nil {
		t.Fatalf("EventsForMonth failed: %v", err)
	}
	if len(month) != 3 {
		t.Fatalf("expected 3 month events, got %d", len(month))
	}
}

func TestServiceArchiveBefore(t *testing.T) {
	service := newTestService()

	oldEvent, _ := service.CreateEvent(CreateInput{UserID: 5, Date: mustDate(2026, 4, 30), Text: "old"})
	_, _ = service.CreateEvent(CreateInput{UserID: 5, Date: mustDate(2026, 5, 1), Text: "fresh"})

	archived, err := service.ArchiveBefore(mustDate(2026, 5, 1))
	if err != nil {
		t.Fatalf("ArchiveBefore failed: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != oldEvent.ID {
		t.Fatalf("expected only old event archived, got %+v", archived)
	}

	active, err := service.EventsForMonth(5, mustDate(2026, 4, 1))
	if err != nil {
		t.Fatalf("EventsForMonth failed: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected no active April events, got %+v", active)
	}
}

func TestServiceReturnsBusinessErrors(t *testing.T) {
	service := newTestService()

	_, err := service.CreateEvent(CreateInput{UserID: 0, Date: mustDate(2026, 5, 16), Text: "bad"})
	if !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, got %v", err)
	}

	err = service.DeleteEvent(1, 404)
	if !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("expected ErrEventNotFound, got %v", err)
	}
}

func newTestService() *Service {
	return NewServiceWithClock(NewMemoryStore(), func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})
}

func mustDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
