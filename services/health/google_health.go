package health

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

const googleHealthAPIBaseURL = "https://health.googleapis.com/v4"

type GoogleHealthAPIError struct {
	DataType   string
	Action     string
	StatusCode int
	Response   string
}

func (e *GoogleHealthAPIError) Error() string {
	return fmt.Sprintf(
		"Google Health API for %s using %s returned status %d: %s",
		e.DataType,
		e.Action,
		e.StatusCode,
		e.Response,
	)
}

func (h *Handler) FetchHealthDataWithRetry(
	ctx context.Context,
	userID int64,
	accessToken string,
	dataType string,
	action string,
	today time.Time,
) ([]byte, string, error) {
	return fetchGoogleHealthWithTokenRefresh(
		accessToken,
		func(token string) ([]byte, error) {
			return h.FetchHealthData(ctx, token, dataType, action, today)
		},
		func() (string, error) {
			return h.RefreshAccessToken(ctx, userID)
		},
	)
}

func fetchGoogleHealthWithTokenRefresh(
	accessToken string,
	fetch func(string) ([]byte, error),
	refresh func() (string, error),
) ([]byte, string, error) {
	body, err := fetch(accessToken)
	if err == nil {
		log.Printf("component=google_health event=api_fetch_succeeded")
		return body, accessToken, nil
	}

	var apiError *GoogleHealthAPIError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusUnauthorized {
		log.Printf("component=google_health event=api_fetch_failed error=%q", err)
		return nil, accessToken, err
	}

	log.Printf("component=google_health event=access_token_unauthorized_refreshing")
	refreshedToken, refreshErr := refresh()
	if refreshErr != nil {
		var reauthorizationError *GoogleReauthorizationRequiredError
		if errors.As(refreshErr, &reauthorizationError) {
			log.Printf("component=google_health event=reauthorization_required")
			return nil, "", refreshErr
		}
		log.Printf("component=google_health event=token_refresh_failed error=%q", refreshErr)
		return nil, "", fmt.Errorf(
			"Google rejected the saved access token (%v) and token refresh failed: %w",
			err,
			refreshErr,
		)
	}

	body, err = fetch(refreshedToken)
	if errors.As(err, &apiError) && apiError.StatusCode == http.StatusUnauthorized {
		log.Printf("component=google_health event=refreshed_token_unauthorized")
		return nil, "", &GoogleReauthorizationRequiredError{Cause: err}
	}
	if err != nil {
		log.Printf("component=google_health event=api_fetch_after_refresh_failed error=%q", err)
	} else {
		log.Printf("component=google_health event=api_fetch_after_refresh_succeeded")
	}

	return body, refreshedToken, err
}

func (h *Handler) FetchHealthData(ctx context.Context, accessToken string, dataType string, action string, today time.Time) ([]byte, error) {
	log.Printf("component=google_health event=api_request_started data_type=%s action=%s", dataType, action)
	var (
		method      string
		apiURL      string
		requestBody []byte
		err         error
	)

	switch action {
	case "dailyRollUp":
		tomorrow := today.AddDate(0, 0, 1)
		body := fmt.Sprintf(`{
			"range": {
				"start": {
					"date": {
						"year": %d,
						"month": %d,
						"day": %d
					},
					"time": {
						"hours": 0,
						"minutes": 0,
						"seconds": 0,
						"nanos": 0
					}
				},
				"end": {
					"date": {
						"year": %d,
						"month": %d,
						"day": %d
					},
					"time": {
						"hours": 0,
						"minutes": 0,
						"seconds": 0,
						"nanos": 0
					}
				}
			},
			"windowSizeDays": 1
		}`, today.Year(), int(today.Month()), today.Day(), tomorrow.Year(), int(tomorrow.Month()), tomorrow.Day())

		requestBody = []byte(body)
		method = http.MethodPost
		apiURL = fmt.Sprintf("%s/users/me/dataTypes/%s/dataPoints:dailyRollUp", googleHealthAPIBaseURL, dataType)

	case "list":
		method = http.MethodGet
		apiURL = fmt.Sprintf("%s/users/me/dataTypes/%s/dataPoints", googleHealthAPIBaseURL, dataType)

	case "reconcile":
		method = http.MethodGet
		apiURL = fmt.Sprintf("%s/users/me/dataTypes/%s/dataPoints:reconcile", googleHealthAPIBaseURL, dataType)

	case "sleepYesterday":
		yesterday := today.AddDate(0, 0, -1)
		startOfYesterday := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, yesterday.Location())
		endOfRange := startOfYesterday.AddDate(0, 0, 2)
		startUTC := startOfYesterday.UTC()
		endUTC := endOfRange.UTC()

		filter := fmt.Sprintf(`sleep.interval.end_time >= "%s" AND sleep.interval.end_time < "%s"`, startUTC.Format(time.RFC3339), endUTC.Format(time.RFC3339))
		method = http.MethodGet
		apiURL = fmt.Sprintf("%s/users/me/dataTypes/%s/dataPoints?filter=%s", googleHealthAPIBaseURL, dataType, url.QueryEscape(filter))
	default:
		return nil, fmt.Errorf("unsupported Google Health API action: %s", action)
	}

	var requestReader io.Reader
	if requestBody != nil {
		requestReader = bytes.NewReader(requestBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, apiURL, requestReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create Google Health request for %s: %w", dataType, err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("component=google_health event=api_request_failed data_type=%s action=%s error=%q", dataType, action, err)
		return nil, fmt.Errorf("failed to call Google Health API for %s using %s: %w", dataType, action, err)
	}
	defer resp.Body.Close()
	log.Printf("component=google_health event=api_response_received data_type=%s action=%s status=%d", dataType, action, resp.StatusCode)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("component=google_health event=response_read_failed data_type=%s action=%s error=%q", dataType, action, err)
		return nil, fmt.Errorf("failed to read Google Health response for %s: %w", dataType, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &GoogleHealthAPIError{
			DataType:   dataType,
			Action:     action,
			StatusCode: resp.StatusCode,
			Response:   string(responseBody),
		}
	}

	return responseBody, nil
}
