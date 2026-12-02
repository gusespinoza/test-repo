package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSMiddlewareAllowsConfiguredOriginsAndPreflight(t *testing.T) {
	origins := []string{
		"http://localhost:4200",
		"https://tu-app.vercel.app",
		"https://test-repo-vp7z.onrender.com",
	}

	for _, origin := range origins {
		t.Run(origin, func(t *testing.T) {
			nextCalled := false
			handler := corsMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				nextCalled = true
			}))
			request := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
			request.Header.Set("Origin", origin)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", response.Code)
			}
			if nextCalled {
				t.Fatal("OPTIONS request should not reach the next handler")
			}
			if got := response.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, origin)
			}
			if got := response.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Fatalf("Access-Control-Allow-Credentials = %q, want true", got)
			}
			if got := response.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, PUT, DELETE, OPTIONS" {
				t.Fatalf("unexpected Access-Control-Allow-Methods: %q", got)
			}
			if got := response.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Authorization" {
				t.Fatalf("unexpected Access-Control-Allow-Headers: %q", got)
			}
		})
	}
}

func TestCORSMiddlewareDoesNotAllowUnlistedOrigins(t *testing.T) {
	nextCalled := false
	handler := corsMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if !nextCalled {
		t.Fatal("non-preflight request should reach the next handler")
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected Access-Control-Allow-Origin header: %q", got)
	}
}
