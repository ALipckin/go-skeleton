package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	routes := NewHandler("test-token")

	response := httptest.NewRecorder()
	routes.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusOK || response.Body.String() != "ok\n" {
		t.Fatalf("health returned %d %q", response.Code, response.Body)
	}

	for _, route := range []struct {
		path string
		body string
	}{
		{path: "/v1/ping", body: "pong"},
		{path: "/users/me", body: "user profile data\n"},
	} {
		t.Run(route.path, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				headers []string
				status  int
			}{
				{name: "accepted", headers: []string{"Bearer test-token"}, status: http.StatusOK},
				{name: "scheme case insensitive", headers: []string{"bearer test-token"}, status: http.StatusOK},
				{name: "missing", status: http.StatusUnauthorized},
				{name: "empty", headers: []string{"Bearer "}, status: http.StatusUnauthorized},
				{name: "wrong scheme", headers: []string{"Basic test-token"}, status: http.StatusUnauthorized},
				{name: "wrong token", headers: []string{"Bearer bad-token"}, status: http.StatusUnauthorized},
				{name: "extra token", headers: []string{"Bearer test-token extra"}, status: http.StatusUnauthorized},
				{name: "duplicate", headers: []string{"Bearer test-token", "Bearer bad-token"}, status: http.StatusUnauthorized},
			} {
				t.Run(tc.name, func(t *testing.T) {
					request := httptest.NewRequest(http.MethodGet, route.path, nil)
					for _, value := range tc.headers {
						request.Header.Add("Authorization", value)
					}
					response := httptest.NewRecorder()
					routes.ServeHTTP(response, request)
					if response.Code != tc.status {
						t.Fatalf("got status %d, want %d", response.Code, tc.status)
					}
					if tc.status == http.StatusOK {
						if response.Body.String() != route.body {
							t.Fatalf("got body %q, want %q", response.Body, route.body)
						}
						return
					}
					if response.Header().Get("Content-Type") != "application/json" ||
						response.Header().Get("WWW-Authenticate") != "Bearer" ||
						response.Body.String() != "{\"error\":\"unauthorized\"}\n" {
						t.Fatalf("unexpected unauthorized response: %v %q", response.Header(), response.Body)
					}
				})
			}
		})
	}
}
