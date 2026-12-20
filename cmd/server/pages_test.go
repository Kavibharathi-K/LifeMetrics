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
	router.Get("/", HomePage)
	router.Get("/health", HealthPage)
	router.Get("/health/{section}", HealthSectionPage)

	tests := []struct {
		path           string
		expectedText   string
		unexpectedText string
		orderedText    []string
	}{
		{
			path:           "/",
			expectedText:   "nutrition-dashboard",
			unexpectedText: "healthAutoSyncEnabled",
		},
		{
			path:           "/health",
			expectedText:   "healthAutoSyncEnabled",
			unexpectedText: "This section will be available soon.",
			orderedText: []string{
				"healthSyncButton",
				"healthConnectionCard",
				"healthAutoSyncEnabled",
			},
		},
		{
			path:           "/health/activity",
			expectedText:   "Period comparison",
			unexpectedText: "health-day-navigator",
			orderedText: []string{
				"health-activity-metrics-grid",
				"Period comparison",
				"Daily activity",
				"Selected day",
			},
		},
		{
			path:           "/health/sleep",
			expectedText:   "Period comparison",
			unexpectedText: "health-day-navigator",
			orderedText: []string{
				"health-sleep-metrics-grid",
				"Period comparison",
				"Daily sleep",
				"Selected night",
			},
		},
		{
			path:           "/health/vitals",
			expectedText:   "Daily vitals",
			unexpectedText: "health-day-navigator",
			orderedText: []string{
				"Vitals period averages",
				"Period comparison",
				"Daily vitals",
				"Selected day",
			},
		},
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

			previousIndex := -1
			for _, text := range test.orderedText {
				index := strings.Index(body, text)
				if index <= previousIndex {
					t.Errorf("%q is missing or out of order", text)
					break
				}
				previousIndex = index
			}
		})
	}
}
