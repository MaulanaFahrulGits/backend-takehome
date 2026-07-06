package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"app/internal/middleware"
	"app/internal/utils"
)

func TestAuthMiddleware(t *testing.T) {
	// Generate valid token for success case
	validToken, err := utils.GenerateJWT(123, "test@example.com")
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := r.Context().Value(middleware.UserIDKey).(int)
		if !ok || uid != 123 {
			t.Error("UserIDKey missing or incorrect in context")
		}

		email, ok := r.Context().Value(middleware.EmailKey).(string)
		if !ok || email != "test@example.com" {
			t.Error("EmailKey missing or incorrect in context")
		}

		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "Success",
			authHeader:     "Bearer " + validToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "MissingHeader",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "InvalidPrefix",
			authHeader:     "Basic " + validToken,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "InvalidToken",
			authHeader:     "Bearer invalidtoken123",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/posts", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rr := httptest.NewRecorder()
			handler := middleware.AuthMiddleware(nextHandler)
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}
