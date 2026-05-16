package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

type Logger interface {
	Log(message string)
}

type ReminderTask struct {
	EventID    int64
	UserID     int64
	Text       string
	ReminderAt time.Time
}

type ReminderWorker struct {
	tasks chan ReminderTask
	log   Logger
	now   func() time.Time

	wg sync.WaitGroup
}

func NewReminderWorker(buffer int, log Logger) *ReminderWorker {
	if buffer <= 0 {
		buffer = 1
	}

	return &ReminderWorker{
		tasks: make(chan ReminderTask, buffer),
		log:   log,
		now:   time.Now,
	}
}

func NewReminderWorkerWithClock(buffer int, log Logger, now func() time.Time) *ReminderWorker {
	worker := NewReminderWorker(buffer, log)
	worker.now = now
	return worker
}

func (w *ReminderWorker) Enqueue(event calendar.Event) bool {
	if event.ReminderAt == nil {
		return true
	}

	task := ReminderTask{
		EventID:    event.ID,
		UserID:     event.UserID,
		Text:       event.Text,
		ReminderAt: *event.ReminderAt,
	}

	select {
	case w.tasks <- task:
		return true
	default:
		return false
	}
}

func (w *ReminderWorker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			w.wg.Wait()
			return
		case task := <-w.tasks:
			w.wg.Add(1)
			go w.handleTask(ctx, task)
		}
	}
}

func (w *ReminderWorker) handleTask(ctx context.Context, task ReminderTask) {
	defer w.wg.Done()

	delay := time.Until(task.ReminderAt)
	if w.now != nil {
		delay = task.ReminderAt.Sub(w.now())
	}
	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}

	if w.log != nil {
		w.log.Log(fmt.Sprintf("reminder: user_id=%d event_id=%d event=%q", task.UserID, task.EventID, task.Text))
	}
}
