package worker

import (
	"context"
	"fmt"
	"time"

	"wbtech-l4/task3/internal/calendar"
)

type ArchiveService interface {
	ArchiveBefore(cutoff time.Time) ([]calendar.Event, error)
}

type Archiver struct {
	service ArchiveService
	log     Logger
	now     func() time.Time
}

func NewArchiver(service ArchiveService, log Logger) *Archiver {
	return &Archiver{
		service: service,
		log:     log,
		now:     time.Now,
	}
}

func NewArchiverWithClock(service ArchiveService, log Logger, now func() time.Time) *Archiver {
	archiver := NewArchiver(service, log)
	archiver.now = now
	return archiver
}

func (a *Archiver) Run(ctx context.Context, interval time.Duration, olderThan time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	a.archive(olderThan)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.archive(olderThan)
		}
	}
}

func (a *Archiver) archive(olderThan time.Duration) {
	cutoff := a.now().Add(-olderThan)
	events, err := a.service.ArchiveBefore(cutoff)
	if err != nil {
		if a.log != nil {
			a.log.Log("archive failed: " + err.Error())
		}
		return
	}
	if len(events) == 0 || a.log == nil {
		return
	}

	a.log.Log(fmt.Sprintf("archived %d old events before %s", len(events), cutoff.Format("2006-01-02")))
}
