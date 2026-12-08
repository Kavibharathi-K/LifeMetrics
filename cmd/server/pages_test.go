package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHealthPagesRender(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	router := chi.NewRouter()
	router.Get("/health", HealthPage)
	router.Get("/health/{section}", HealthSectionPage)

	tests := []struct {
		path           string
		expectedText   string
		unexpectedText string
	}{
		{path: "/health", expectedText: "Steps today", unexpectedText: "This section will be available soon."},
		{path: "/health/activity", expectedText: "This section will be available soon.", unexpectedText: "Steps today"},
		{path: "/health/sleep", expectedText: "This section will be available soon.", unexpectedText: "Steps today"},
		{path: "/health/vitals", expectedText: "This section will be available soon.", unexpectedText: "Steps today"},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}

			body := response.Body.String()
			if !strings.Contains(body, test.expectedText) {
				t.Errorf("response missing %q", test.expectedText)
			}
			if strings.Contains(body, test.unexpectedText) {
				t.Errorf("response unexpectedly contains %q", test.unexpectedText)
			}
		})
	}
}
