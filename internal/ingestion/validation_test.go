package ingestion

import "testing"

func TestEventValidate(t *testing.T) {
	tests := []struct {
		name    string
		event   Event
		wantErr bool
	}{
		{
			name: "valid event",
			event: Event{
				EventType: "purchase",
				UserID:    "user_123",
				Amount:    49.99,
			},
			wantErr: false,
		},
		{
			name:    "empty event",
			event:   Event{},
			wantErr: true,
		},
		{
			name: "negative event",
			event: Event{
				EventType: "purchase",
				UserID:    "user_123",
				Amount:    -10,
			},
			wantErr: true,
		},
		{
			name: "empty event type event",
			event: Event{
				EventType: "",
				UserID:    "user_123",
				Amount:    49.99,
			},
			wantErr: true,
		},
		{
			name: "empty user id event",
			event: Event{
				EventType: "purchase",
				UserID:    "",
				Amount:    49.99,
			},
			wantErr: true,
		},
		{
			name: "white space event type event",
			event: Event{
				EventType: "   purchase   ",
				UserID:    "user_123",
				Amount:    49.99,
			},
			wantErr: false,
		},
		{
			name: "white space user id event",
			event: Event{
				EventType: "purchase",
				UserID:    "   user_123   ",
				Amount:    49.99,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
