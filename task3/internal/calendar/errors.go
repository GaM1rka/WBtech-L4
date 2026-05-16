package calendar

import "errors"

var (
	ErrBadRequest    = errors.New("bad request")
	ErrInvalidDate   = errors.New("invalid date")
	ErrEventNotFound = errors.New("event not found")
)
