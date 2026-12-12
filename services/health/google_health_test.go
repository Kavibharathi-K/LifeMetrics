package health

import (
	"errors"
	"net/http"
	"testing"
)

func TestFetchGoogleHealthWithTokenRefreshRetriesUnauthorizedRequest(t *testing.T) {
	requests := 0
	refreshed := false

	body, token, err := fetchGoogleHealthWithTokenRefresh(
		"expired-access-token",
		func(accessToken string) ([]byte, error) {
			requests++
			if requests == 1 {
				if accessToken != "expired-access-token" {
					t.Errorf("first access token = %q, want expired token", accessToken)
				}
				return nil, &GoogleHealthAPIError{StatusCode: http.StatusUnauthorized}
			}
			if accessToken != "fresh-access-token" {
				t.Errorf("retry access token = %q, want fresh token", accessToken)
			}
			return []byte(`{"ok":true}`), nil
		},
		func() (string, error) {
			refreshed = true
			return "fresh-access-token", nil
		},
	)

	if err != nil {
		t.Fatalf("fetchGoogleHealthWithTokenRefresh() error = %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %q, want successful response", body)
	}
	if token != "fresh-access-token" {
		t.Errorf("token = %q, want fresh access token", token)
	}
	if requests != 2 || !refreshed {
		t.Errorf("requests = %d, refreshed = %t, want 2 requests and a refresh", requests, refreshed)
	}
}

func TestFetchGoogleHealthWithTokenRefreshRequiresReauthorizationAfterSecondUnauthorized(t *testing.T) {
	requests := 0
	_, _, err := fetchGoogleHealthWithTokenRefresh(
		"expired-access-token",
		func(string) ([]byte, error) {
			requests++
			return nil, &GoogleHealthAPIError{StatusCode: http.StatusUnauthorized}
		},
		func() (string, error) {
			return "fresh-access-token", nil
		},
	)

	var reauthorizationError *GoogleReauthorizationRequiredError
	if !errors.As(err, &reauthorizationError) {
		t.Fatalf("error = %v, want GoogleReauthorizationRequiredError", err)
	}
	if requests != 2 {
		t.Errorf("requests = %d, want 2", requests)
	}
}

func TestFetchGoogleHealthDoesNotRefreshForOtherFailures(t *testing.T) {
	refreshed := false
	_, token, err := fetchGoogleHealthWithTokenRefresh(
		"current-access-token",
		func(string) ([]byte, error) {
			return nil, &GoogleHealthAPIError{StatusCode: http.StatusForbidden}
		},
		func() (string, error) {
			refreshed = true
			return "fresh-access-token", nil
		},
	)

	if err == nil {
		t.Fatal("expected API error")
	}
	if refreshed {
		t.Error("refresh called for a non-401 response")
	}
	if token != "current-access-token" {
		t.Errorf("token = %q, want original token", token)
	}
}
