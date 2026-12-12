package health

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/oauth2"
)

type HealthConnection struct {
	ProviderUserID string
	AccessToken    string
	RefreshToken   string
	ExpiresAt      time.Time
}

type GoogleReauthorizationRequiredError struct {
	Cause error
}

func (e *GoogleReauthorizationRequiredError) Error() string {
	return "Google Health authorization expired or was revoked. Reconnect Google Health to continue."
}

func (e *GoogleReauthorizationRequiredError) Unwrap() error {
	return e.Cause
}

func (h *Handler) GetValidAccessToken(
	ctx context.Context,
	userID int64,
) (string, error) {
	connection, err := h.Repo.GetHealthConnection(ctx, userID, "google_health")
	if err != nil {
		return "", err
	}

	return h.getValidAccessTokenForConnection(ctx, userID, connection)
}

func (h *Handler) getValidAccessTokenForConnection(
	ctx context.Context,
	userID int64,
	connection *HealthConnection,
) (string, error) {
	if connection == nil {
		return "", errors.New("Google Health connection is missing")
	}

	if connection.AccessToken != "" &&
		time.Now().Before(connection.ExpiresAt.Add(-2*time.Minute)) {
		return connection.AccessToken, nil
	}

	return h.refreshAccessToken(ctx, userID, connection)
}

func (h *Handler) RefreshAccessToken(
	ctx context.Context,
	userID int64,
) (string, error) {
	connection, err := h.Repo.GetHealthConnection(ctx, userID, "google_health")
	if err != nil {
		return "", err
	}

	return h.refreshAccessToken(ctx, userID, connection)
}

func (h *Handler) refreshAccessToken(
	ctx context.Context,
	userID int64,
	connection *HealthConnection,
) (string, error) {
	if connection == nil || connection.RefreshToken == "" {
		return "", &GoogleReauthorizationRequiredError{
			Cause: errors.New("Google Health refresh token is missing"),
		}
	}

	config := GoogleOAuthConfig()
	newToken, err := refreshGoogleOAuthToken(
		ctx,
		config,
		connection.RefreshToken,
	)
	if err != nil {
		return "", fmt.Errorf("refresh Google Health access token: %w", err)
	}

	if newToken.AccessToken == "" {
		return "", errors.New("Google returned an empty access token")
	}

	refreshToken := newToken.RefreshToken
	if refreshToken == "" {
		refreshToken = connection.RefreshToken
	}

	if err := h.Repo.UpsertHealthConnection(
		ctx,
		userID,
		"google_health",
		connection.ProviderUserID,
		newToken.AccessToken,
		refreshToken,
		newToken.Expiry,
	); err != nil {
		return "", fmt.Errorf("store refreshed Google Health token: %w", err)
	}

	connection.AccessToken = newToken.AccessToken
	connection.RefreshToken = refreshToken
	connection.ExpiresAt = newToken.Expiry

	return newToken.AccessToken, nil
}

func refreshGoogleOAuthToken(
	ctx context.Context,
	config *oauth2.Config,
	refreshToken string,
) (*oauth2.Token, error) {
	if refreshToken == "" {
		return nil, &GoogleReauthorizationRequiredError{
			Cause: errors.New("Google Health refresh token is missing"),
		}
	}

	tokenSource := config.TokenSource(ctx, &oauth2.Token{
		RefreshToken: refreshToken,
	})

	token, err := tokenSource.Token()
	if err != nil {
		var retrieveError *oauth2.RetrieveError
		if errors.As(err, &retrieveError) && retrieveError.ErrorCode == "invalid_grant" {
			return nil, &GoogleReauthorizationRequiredError{Cause: err}
		}
		return nil, err
	}

	return token, nil
}
