package messaging

import "github.com/google/uuid"

type UserUpdated struct {
	UserID    uuid.UUID `json:"user_id"`
	SpotifyID string    `json:"spotify_id"`
	Status    string    `json:"status"`
}
