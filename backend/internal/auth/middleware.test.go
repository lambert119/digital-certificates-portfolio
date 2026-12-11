package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"coursework/internal/sessions"
)

func TestCSRFMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		token          string
		expectedStatus int
	}{
		{
			name:           "Missing token",
			token:          "",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Invalid token",
			token:          "wrong-token",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Valid token",
			token:          "test-csrf-token",
			expectedStatus: http.StatusOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			called := false

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			handler := CSRFMiddleware(next)

			req := httptest.NewRequest(
				http.MethodPost,
				"/test",
				nil,
			)

			data := AuthData{
				Session: sessions.Session{
					CSRFToken: "test-csrf-token",
				},
			}

			ctx := context.WithValue(
				req.Context(),
				authContextKey,
				data,
			)

			req = req.WithContext(ctx)

			if test.token != "" {
				req.Header.Set("X-CSRF-Token", test.token)
			}

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != test.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					test.expectedStatus,
					recorder.Code,
				)
			}

			if called != (test.expectedStatus == http.StatusOK) {
				t.Fatal("unexpected handler execution")
			}
		})
	}
}

//сделано через чат гпт
