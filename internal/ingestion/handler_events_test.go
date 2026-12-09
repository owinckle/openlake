package ingestion

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type MockEventStore struct {
	Called bool
	Err    error
}

func (m *MockEventStore) InsertEvent(
	ctx context.Context,
	eventType string,
	userID string,
	amount float64,
) error {
	m.Called = true
	return m.Err
}

func TestEventsHandler(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		body            string
		wantStatus      int
		storeErr        error
		wantStoreCalled bool
	}{
		{
			name:            "valid event",
			method:          http.MethodPost,
			body:            `{"event_type":"purchase","user_id":"user_123","amount":49.99}`,
			wantStatus:      http.StatusAccepted,
			wantStoreCalled: true,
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
		{
			name:            "storage failure",
			method:          http.MethodPost,
			body:            `{"event_type":"purchase","user_id":"user_123","amount":49.99}`,
			wantStatus:      http.StatusInternalServerError,
			storeErr:        errors.New("database unavailable"),
			wantStoreCalled: true,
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

			store := &MockEventStore{Err: tt.storeErr}
			handler := NewHandler(store)
			handler.Events(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if store.Called != tt.wantStoreCalled {
				t.Errorf("store called = %v, want %v", store.Called, tt.wantStoreCalled)
			}
		})
	}
}
