package usda

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestUSDARoutesRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router)

	request := httptest.NewRequest(http.MethodGet, "/usda/searchfoods?query=apple", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
	}
}
