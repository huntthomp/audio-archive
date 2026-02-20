package messaging

import (
	"time"

	"github.com/google/uuid"
)

type OutboxService struct {
	EventVersion int
	Source       string
}

func NewOutboxService(source string) *OutboxService {
	return &OutboxService{
		EventVersion: 1,
		Source:       source,
	}
}

// GenerateEvent generates a standard event object to be passed to RabbitMQ
func (o *OutboxService) GenerateEvent(eventType string, data interface{}) StandardizedEvent {
	eventID := uuid.New()
	return StandardizedEvent{
		EventID:        eventID,
		EventType:      eventType,
		EventVersion:   o.EventVersion,
		EventTimestamp: time.Now().UTC().Format(time.RFC3339),
		Source:         o.Source,
		Data:           data,
	}
}
