package calendar

import "time"

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func NewServiceWithClock(store Store, now func() time.Time) *Service {
	service := NewService(store)
	service.now = now
	return service
}

func (s *Service) CreateEvent(input CreateInput) (Event, error) {
	if input.UserID <= 0 || input.Text == "" || input.Date.IsZero() {
		return Event{}, ErrBadRequest
	}

	now := s.now()
	event := Event{
		UserID:     input.UserID,
		Date:       normalizeDate(input.Date),
		Text:       input.Text,
		ReminderAt: normalizeOptionalTime(input.ReminderAt),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	return s.store.Create(event)
}

func (s *Service) UpdateEvent(input UpdateInput) (Event, error) {
	if input.ID <= 0 || input.UserID <= 0 || input.Text == "" || input.Date.IsZero() {
		return Event{}, ErrBadRequest
	}

	event := Event{
		ID:         input.ID,
		UserID:     input.UserID,
		Date:       normalizeDate(input.Date),
		Text:       input.Text,
		ReminderAt: normalizeOptionalTime(input.ReminderAt),
		UpdatedAt:  s.now(),
	}

	return s.store.Update(event)
}

func (s *Service) DeleteEvent(userID, id int64) error {
	if userID <= 0 || id <= 0 {
		return ErrBadRequest
	}

	return s.store.Delete(userID, id)
}

func (s *Service) EventsForDay(userID int64, date time.Time) ([]Event, error) {
	if userID <= 0 || date.IsZero() {
		return nil, ErrBadRequest
	}

	day := normalizeDate(date)
	return s.store.EventsForPeriod(userID, day, day)
}

func (s *Service) EventsForWeek(userID int64, date time.Time) ([]Event, error) {
	if userID <= 0 || date.IsZero() {
		return nil, ErrBadRequest
	}

	from := normalizeDate(date)
	to := from.AddDate(0, 0, 6)
	return s.store.EventsForPeriod(userID, from, to)
}

func (s *Service) EventsForMonth(userID int64, date time.Time) ([]Event, error) {
	if userID <= 0 || date.IsZero() {
		return nil, ErrBadRequest
	}

	normalized := normalizeDate(date)
	from := time.Date(normalized.Year(), normalized.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, -1)
	return s.store.EventsForPeriod(userID, from, to)
}

func (s *Service) ArchiveBefore(cutoff time.Time) ([]Event, error) {
	if cutoff.IsZero() {
		return nil, ErrBadRequest
	}

	return s.store.ArchiveBefore(normalizeDate(cutoff))
}

func (s *Service) ArchivedEvents() ([]Event, error) {
	return s.store.ArchivedEvents()
}

func normalizeDate(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func normalizeOptionalTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	utc := t.UTC()
	return &utc
}
