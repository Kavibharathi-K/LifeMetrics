package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

func TestRefreshGoogleOAuthTokenUsesStoredRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse token request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if got := r.Form.Get("grant_type"); got != "refresh_token" {
			t.Errorf("grant_type = %q, want refresh_token", got)
		}
		if got := r.Form.Get("refresh_token"); got != "stored-refresh-token" {
			t.Errorf("refresh_token = %q, want stored refresh token", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new-access-token","token_type":"Bearer","expires_in":3600}`))
	}))
	defer server.Close()

	config := &oauth2.Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			TokenURL: server.URL,
		},
	}

	token, err := refreshGoogleOAuthToken(
		context.Background(),
		config,
		"stored-refresh-token",
	)
	if err != nil {
		t.Fatalf("refreshGoogleOAuthToken() error = %v", err)
	}
	if token.AccessToken != "new-access-token" {
		t.Errorf("AccessToken = %q, want new access token", token.AccessToken)
	}
	if token.RefreshToken != "stored-refresh-token" {
		t.Errorf("RefreshToken = %q, want stored refresh token", token.RefreshToken)
	}
}

func TestRefreshGoogleOAuthTokenRequiresReauthorizationForInvalidGrant(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"expired token"}`))
	}))
	defer server.Close()

	config := &oauth2.Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			TokenURL: server.URL,
		},
	}

	_, err := refreshGoogleOAuthToken(
		context.Background(),
		config,
		"expired-refresh-token",
	)
	var reauthorizationError *GoogleReauthorizationRequiredError
	if !errors.As(err, &reauthorizationError) {
		t.Fatalf("error = %v, want GoogleReauthorizationRequiredError", err)
	}
}

func TestGoogleHealthSyncErrorRequiresReauthorization(t *testing.T) {
	response := httptest.NewRecorder()
	writeHealthSyncError(
		response,
		"Sync failed",
		&GoogleReauthorizationRequiredError{Cause: errors.New("invalid_grant")},
	)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}

	var body struct {
		Error                   string `json:"error"`
		ReauthorizationRequired bool   `json:"reauthorization_required"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.ReauthorizationRequired {
		t.Error("reauthorization_required = false, want true")
	}
	if body.Error == "" {
		t.Error("error message is empty")
	}
}
