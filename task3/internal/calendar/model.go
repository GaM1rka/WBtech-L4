package calendar

import "time"

type Event struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Date       time.Time  `json:"date"`
	Text       string     `json:"event"`
	ReminderAt *time.Time `json:"reminder_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

type CreateInput struct {
	UserID     int64
	Date       time.Time
	Text       string
	ReminderAt *time.Time
}

type UpdateInput struct {
	ID         int64
	UserID     int64
	Date       time.Time
	Text       string
	ReminderAt *time.Time
}
