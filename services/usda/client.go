package usda

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func SearchFoods(ctx context.Context, query string) ([]FoodSuggestion, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("food search query is required")
	}

	apiKey := strings.TrimSpace(os.Getenv("USDA_API_KEY"))
	if apiKey == "" {
		return nil, fmt.Errorf("USDA_API_KEY is not configured")
	}

	params := url.Values{}
	params.Set("query", query)
	params.Add("dataType", "Foundation")
	params.Add("dataType", "SR Legacy")
	params.Set("pageSize", "10")
	params.Set("api_key", apiKey)

	endpoint := "https://api.nal.usda.gov/fdc/v1/foods/search?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create USDA search request: %w", err)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("USDA search request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("USDA API returned status %d", resp.StatusCode)
	}

	var searchResponse SearchResponse

	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		return nil, err
	}

	suggestions := make([]FoodSuggestion, 0)

	for _, food := range searchResponse.Foods {

		if shouldSkipFood(food.Description) {
			continue
		}

		suggestions = append(suggestions, MapFood(food))
	}

	return suggestions, nil
}

func shouldSkipFood(name string) bool {

	name = strings.ToLower(name)

	blockedWords := []string{
		"lunchmeat",
		"deli",
		"breaded",
		"fat-free",
		"sliced",
		"oven-roasted",
		"microwaved",
		"mesquite",
		"honey glazed",
	}

	for _, word := range blockedWords {
		if strings.Contains(name, word) {
			return true
		}
	}

	return false
}
