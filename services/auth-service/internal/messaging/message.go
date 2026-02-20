package messaging

import "github.com/google/uuid"

// StandardizedEvent is a standardized event object strucutre
// that all microservices use when publishing any event
type StandardizedEvent struct {
	EventID        uuid.UUID   `json:"event_id"`
	EventType      string      `json:"event_type"`
	EventVersion   int         `json:"event_version"`
	EventTimestamp string      `json:"event_timestamp"`
	Source         string      `json:"Source"`
	Data           interface{} `json:"data"`
}
