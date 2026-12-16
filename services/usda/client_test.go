package usda

import (
	"context"
	"strings"
	"testing"
)

func TestSearchFoodsRequiresConfiguredAPIKey(t *testing.T) {
	t.Setenv("USDA_API_KEY", "")

	_, err := SearchFoods(context.Background(), "apple")
	if err == nil || !strings.Contains(err.Error(), "USDA_API_KEY") {
		t.Fatalf("expected missing API key error, got %v", err)
	}
}
