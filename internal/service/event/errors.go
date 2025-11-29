package event

import "errors"

var (
	ErrEventExist          = errors.New("event exist")
	ErrEventNotFound       = errors.New("event not found")
	ErrBadDateEvent        = errors.New("incorrect date time")
	ErrBadNotificationTime = errors.New("incorrect notification time")
	ErrInvalidRange        = errors.New("invalid range")
)
