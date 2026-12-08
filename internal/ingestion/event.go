package ingestion

type Event struct {
	EventType string  `json:"event_type"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
}
