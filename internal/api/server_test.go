package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type profileStub struct{}

func (profileStub) GetProfile(string) string { return "user profile data" }

func TestRoutesWithOnlyProfileDependency(t *testing.T) {
	routes := NewHandler(profileStub{}).Routes()

	for _, tc := range []struct {
		path string
		body string
	}{
		{path: "/health", body: "ok\n"},
		{path: "/users/me", body: "user profile data\n"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			routes.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != http.StatusOK || response.Body.String() != tc.body {
				t.Fatalf("got %d %q, want %d %q", response.Code, response.Body, http.StatusOK, tc.body)
			}
		})
	}
}
