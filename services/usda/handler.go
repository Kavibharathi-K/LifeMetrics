package usda

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (h *Handler) SearchFoods(w http.ResponseWriter, r *http.Request) {

	query := strings.TrimSpace(r.URL.Query().Get("query"))

	if query == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}

	foods, err := SearchFoods(r.Context(), query)
	if err != nil {
		http.Error(w, "USDA food search failed", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(foods)
}
