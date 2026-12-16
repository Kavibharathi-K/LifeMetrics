package food

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestFoodRoutesRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil)

	request := httptest.NewRequest(http.MethodGet, "/foods/listfoods", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
	}
}
