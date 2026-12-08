package ingestion

import (
	"errors"
	"strings"
)

func (e Event) Validate() error {
	eventType := strings.TrimSpace(e.EventType)
	if eventType == "" {
		return errors.New("event type is required")
	}

	if e.Amount < 0 {
		return errors.New("amount must be 0 or higher")
	}

	userID := strings.TrimSpace(e.UserID)
	if userID == "" {
		return errors.New("user ID is required")
	}

	return nil
}
