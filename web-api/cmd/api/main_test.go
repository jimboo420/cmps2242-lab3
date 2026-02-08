package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name          string
		handler       http.HandlerFunc
		expectedStatus int
		expectedBody  string
	}{
		{
			name:          "Home Handler",
			handler:       home,
			expectedStatus: http.StatusOK,
			expectedBody:  "Welcome to the Shapes API",
		},
		{
			name:          "Health Handler",
			handler:       health,
			expectedStatus: http.StatusOK,
			expectedBody:  "Server is running",
		},
		{
			name:          "About Handler",
			handler:       about,
			expectedStatus: http.StatusOK,
			expectedBody:  "John Doe",
		},
		{
			name:          "Time Handler",
			handler:       timeHandler,
			expectedStatus: http.StatusOK,
			expectedBody:  "",
		},
		{
			name:          "Random Handler",
			handler:       random,
			expectedStatus: http.StatusOK,
			expectedBody:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			rr := httptest.NewRecorder()
			
			handler := http.HandlerFunc(tt.handler)
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("got status %v, expected %v", rr.Code, tt.expectedStatus)
			}

			if tt.name == "Time Handler" {
				_, err := time.Parse(time.RFC3339, rr.Body.String())
				if err != nil {
					t.Errorf("Time Handler returned invalid time format: %v", err)
				}
			} else if tt.name == "Random Handler" {
				body := strings.TrimSpace(rr.Body.String())
				if body == "" {
					t.Errorf("Random Handler returned empty body")
				}
			} else {
				if strings.TrimSpace(rr.Body.String()) != tt.expectedBody {
					t.Errorf("got body %q, expected %q", rr.Body.String(), tt.expectedBody)
				}
			}
		})
	}
}