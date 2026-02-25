package utils

import (
	"fmt"

	"github.com/google/uuid"
)

func StringsToUUIDs(ids []string) ([]uuid.UUID, error) {
	uuids := make([]uuid.UUID, len(ids))
	for i, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("invalid uuid %q: %w", id, err)
		}
		uuids[i] = parsed
	}
	return uuids, nil
}
