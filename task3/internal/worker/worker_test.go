package worker

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

func TestReminderWorkerLogsReminder(t *testing.T) {
	logger := &memoryLogger{}
	now := time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	worker := NewReminderWorkerWithClock(1, logger, func() time.Time {
		return now
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go worker.Run(ctx)

	reminderAt := now.Add(-time.Second)
	ok := worker.Enqueue(calendar.Event{
		ID:         7,
		UserID:     1,
		Text:       "call",
		ReminderAt: &reminderAt,
	})
	if !ok {
		t.Fatal("expected task to be enqueued")
	}

	deadline := time.After(100 * time.Millisecond)
	for {
		if logger.Contains("reminder: user_id=1 event_id=7") {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("expected reminder log, got %+v", logger.messages)
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

func TestArchiverMovesOldEvents(t *testing.T) {
	logger := &memoryLogger{}
	store := calendar.NewMemoryStore()
	service := calendar.NewServiceWithClock(store, func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})

	_, _ = service.CreateEvent(calendar.CreateInput{
		UserID: 1,
		Date:   time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		Text:   "old",
	})
	_, _ = service.CreateEvent(calendar.CreateInput{
		UserID: 1,
		Date:   time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC),
		Text:   "fresh",
	})

	archiver := NewArchiverWithClock(service, logger, func() time.Time {
		return time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	})
	archiver.archive(24 * time.Hour)

	archived, err := service.ArchivedEvents()
	if err != nil {
		t.Fatal(err)
	}
	if len(archived) != 1 || archived[0].Text != "old" {
		t.Fatalf("expected old event to be archived, got %+v", archived)
	}
	if !logger.Contains("archived 1 old events") {
		t.Fatalf("expected archive log, got %+v", logger.messages)
	}
}

type memoryLogger struct {
	mu       sync.Mutex
	messages []string
}

func (l *memoryLogger) Log(message string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.messages = append(l.messages, message)
}

func (l *memoryLogger) Contains(part string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, message := range l.messages {
		if strings.Contains(message, part) {
			return true
		}
	}
	return false
}
