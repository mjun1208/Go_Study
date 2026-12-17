package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	mux := newMux()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "Gacha GET",
			method:     http.MethodGet,
			path:       "/api/v1/gacha/rates",
			wantStatus: http.StatusOK,
		},
		{
			name:       "Health GET",
			method:     http.MethodGet,
			path:       "/healthz",
			wantStatus: http.StatusOK,
		},
		{
			name:       "Gacha POST",
			method:     http.MethodPost,
			path:       "/api/v1/gacha/rates",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "Unknown Path",
			method:     http.MethodGet,
			path:       "/api/v1/unknown",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				tt.method,
				tt.path,
				nil,
			)

			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Errorf("Expected Status=%d, Got=%d", tt.wantStatus, recorder.Code)
			}
		})
	}
}
