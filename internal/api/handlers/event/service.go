package event

import (
	"net/http"

	"l4.3/internal/api/handlers"
	"l4.3/internal/service"
	"l4.3/internal/service/event"
)

type EventHandler struct {
	serv service.EventService
}

func NewEventHandler(serv service.EventService) *EventHandler {
	return &EventHandler{
		serv: serv,
	}
}

func mappingServiceError(err error) handlers.Error {
	var e handlers.Error
	switch err {
	case event.ErrBadDateEvent:
		e.Message = "incorrect date event"
		e.Status = http.StatusBadRequest
	case event.ErrEventExist:
		e.Message = "event exist"
		e.Status = http.StatusBadRequest
	case event.ErrEventNotFound:
		e.Message = "event not found"
		e.Status = http.StatusBadRequest
	case event.ErrBadNotificationTime:
		e.Message = "bad notification time"
		e.Status = http.StatusBadRequest
	case event.ErrInvalidRange:
		e.Message = "invalid range"
		e.Status = http.StatusBadRequest
	default:
		e.Message = "unknow error"
		e.Status = http.StatusInternalServerError
	}
	return e
}
