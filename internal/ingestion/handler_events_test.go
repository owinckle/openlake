package ingestion

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEventsHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{
			name:       "valid event",
			method:     http.MethodPost,
			body:       `{"event_type":"purchase","user_id":"user_123","amount":49.99}`,
			wantStatus: http.StatusAccepted,
		},
		{
			name:       "invalid JSON",
			method:     http.MethodPost,
			body:       `{"event_type":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid event",
			method:     http.MethodPost,
			body:       `{"event_type":"","user_id":"user_123","amount":49.99}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				tt.method,
				"/events",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()
			EventsHandler(rec, req)
			
			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
				return
			}
		})
	}
}
