package converter

import (
	serviceModel "l4.3/internal/model"
	repoModel "l4.3/internal/repository/event/model"
)

func FromRepo(e *repoModel.Event) *serviceModel.Event {
	return &serviceModel.Event{
		ID:               e.ID,
		UserID:           e.UserID,
		Sent:             e.Sent,
		TextEvent:        e.TextEvent,
		NotificationTime: e.NotificationTime,
		DateEvent:        e.DateEvent,
		CreatedAt:        e.CreatedAt,
	}
}

func FromRepoList(e []*repoModel.Event) []*serviceModel.Event {
	events := make([]*serviceModel.Event, 0, len(e))
	for _, event := range e {
		events = append(events, FromRepo(event))
	}
	return events
}
