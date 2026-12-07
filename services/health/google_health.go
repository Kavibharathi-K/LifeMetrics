package health

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const googleHealthAPIBaseURL = "https://health.googleapis.com/v4"

func (h *Handler) FetchHealthData(ctx context.Context, accessToken string, dataType string, action string, today time.Time) ([]byte, error) {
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
		return nil, fmt.Errorf("failed to call Google Health API for %s using %s: %w", dataType, action, err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Google Health response for %s: %w", dataType, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Google Health API for %s using %s returned status %d: %s", dataType, action, resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}
