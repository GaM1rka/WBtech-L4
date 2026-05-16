package calendar

import (
	"sort"
	"sync"
	"time"
)

type Store interface {
	Create(event Event) (Event, error)
	Update(event Event) (Event, error)
	Delete(userID, id int64) error
	EventsForPeriod(userID int64, from, to time.Time) ([]Event, error)
	ArchiveBefore(cutoff time.Time) ([]Event, error)
	ArchivedEvents() ([]Event, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	nextID   int64
	events   map[int64]Event
	archived map[int64]Event
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID:   1,
		events:   make(map[int64]Event),
		archived: make(map[int64]Event),
	}
}

func (s *MemoryStore) Create(event Event) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	event.ID = s.nextID
	s.nextID++
	s.events[event.ID] = event

	return event, nil
}

func (s *MemoryStore) Update(event Event) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.events[event.ID]
	if !ok || existing.UserID != event.UserID {
		return Event{}, ErrEventNotFound
	}

	event.CreatedAt = existing.CreatedAt
	s.events[event.ID] = event
	return event, nil
}

func (s *MemoryStore) Delete(userID, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	event, ok := s.events[id]
	if !ok || event.UserID != userID {
		return ErrEventNotFound
	}

	delete(s.events, id)
	return nil
}

func (s *MemoryStore) EventsForPeriod(userID int64, from, to time.Time) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events := make([]Event, 0)
	for _, event := range s.events {
		if event.UserID != userID {
			continue
		}
		if event.Date.Before(from) || event.Date.After(to) {
			continue
		}
		events = append(events, event)
	}

	sortEvents(events)
	return events, nil
}

func (s *MemoryStore) ArchiveBefore(cutoff time.Time) ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	archived := make([]Event, 0)
	for id, event := range s.events {
		if !event.Date.Before(cutoff) {
			continue
		}

		event.ArchivedAt = &now
		delete(s.events, id)
		s.archived[id] = event
		archived = append(archived, event)
	}

	sortEvents(archived)
	return archived, nil
}

func (s *MemoryStore) ArchivedEvents() ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events := make([]Event, 0, len(s.archived))
	for _, event := range s.archived {
		events = append(events, event)
	}

	sortEvents(events)
	return events, nil
}

func sortEvents(events []Event) {
	sort.Slice(events, func(i, j int) bool {
		if events[i].Date.Equal(events[j].Date) {
			return events[i].ID < events[j].ID
		}
		return events[i].Date.Before(events[j].Date)
	})
}
