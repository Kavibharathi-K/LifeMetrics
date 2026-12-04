package health

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const googleHealthAPIBaseURL = "https://health.googleapis.com/v4"

// DailyActivityResponse represents the daily rollup response from Google Health.
type DailyActivityResponse struct {
	RollupDataPoints []struct {
		CivilStartTime struct {
			Date struct {
				Year  int `json:"year"`
				Month int `json:"month"`
				Day   int `json:"day"`
			} `json:"date"`
		} `json:"civilStartTime"`

		Steps struct {
			CountSum string `json:"countSum"`
		} `json:"steps"`

		Distance struct {
			MillimetersSum string `json:"millimetersSum"`
		} `json:"distance"`

		ActiveEnergyBurned struct {
			KcalSum *float64 `json:"kcalSum"`
		} `json:"activeEnergyBurned"`

		TotalCalories struct {
			KcalSum *float64 `json:"kcalSum"`
		} `json:"totalCalories"`

		ActiveMinutes struct {
			ActiveMinutesRollupByActivityLevel []struct {
				ActivityLevel    string `json:"activityLevel"`
				ActiveMinutesSum string `json:"activeMinutesSum"`
			} `json:"activeMinutesRollupByActivityLevel"`
		} `json:"activeMinutes"`
	} `json:"rollupDataPoints"`
}

type DailyRestingHeartRateResponse struct {
	DataPoints    []DailyRestingHeartRateDataPoint `json:"dataPoints"`
	NextPageToken string                           `json:"nextPageToken"`
}

type DailyRestingHeartRateDataPoint struct {
	DailyRestingHeartRate DailyRestingHeartRateValue `json:"dailyRestingHeartRate"`
}

type DailyRestingHeartRateValue struct {
	Date struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Day   int `json:"day"`
	} `json:"date"`

	BeatsPerMinute string `json:"beatsPerMinute"`
}

type DailyHRVResponse struct {
	DataPoints    []DailyHRVDataPoint `json:"dataPoints"`
	NextPageToken string              `json:"nextPageToken"`
}

type DailyHRVDataPoint struct {
	DailyHeartRateVariability DailyHRVValue `json:"dailyHeartRateVariability"`
}

type DailyHRVValue struct {
	Date struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Day   int `json:"day"`
	} `json:"date"`

	AverageHRVMilliseconds *float64 `json:"averageHeartRateVariabilityMilliseconds"`

	DeepSleepRMSSDMilliseconds *float64 `json:"deepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds"`
}

type SleepResponse struct {
	DataPoints    []SleepDataPoint `json:"dataPoints"`
	NextPageToken string           `json:"nextPageToken"`
}

type SleepDataPoint struct {
	Name  string           `json:"name"`
	Sleep SleepSessionData `json:"sleep"`
}

type SleepSessionData struct {
	Interval SleepInterval `json:"interval"`
	Type     string        `json:"type"`
	Stages   []SleepStage  `json:"stages"`

	Metadata SleepMetadata `json:"metadata"`
	Summary  SleepSummary  `json:"summary"`

	CreateTime string `json:"createTime"`
	UpdateTime string `json:"updateTime"`
}

type SleepInterval struct {
	StartTime      string         `json:"startTime"`
	StartUTCOffset string         `json:"startUtcOffset"`
	EndTime        string         `json:"endTime"`
	EndUTCOffset   string         `json:"endUtcOffset"`
	CivilStartTime *CivilDateTime `json:"civilStartTime"`
	CivilEndTime   *CivilDateTime `json:"civilEndTime"`
}

type CivilDateTime struct {
	Date CivilDate  `json:"date"`
	Time *CivilTime `json:"time"`
}

type CivilDate struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type CivilTime struct {
	Hours   int `json:"hours"`
	Minutes int `json:"minutes"`
	Seconds int `json:"seconds"`
	Nanos   int `json:"nanos"`
}

type SleepStage struct {
	StartTime      string `json:"startTime"`
	StartUTCOffset string `json:"startUtcOffset"`
	EndTime        string `json:"endTime"`
	EndUTCOffset   string `json:"endUtcOffset"`
	Type           string `json:"type"`
	CreateTime     string `json:"createTime"`
	UpdateTime     string `json:"updateTime"`
}

type SleepMetadata struct {
	Processed      bool   `json:"processed"`
	Nap            bool   `json:"nap"`
	MainSleep      bool   `json:"mainSleep"`
	StagesStatus   string `json:"stagesStatus"`
	ManuallyEdited bool   `json:"manuallyEdited"`
	ExternalID     string `json:"externalId"`
}

type SleepSummary struct {
	MinutesInSleepPeriod string              `json:"minutesInSleepPeriod"`
	MinutesAfterWakeUp   string              `json:"minutesAfterWakeUp"`
	MinutesToFallAsleep  string              `json:"minutesToFallAsleep"`
	MinutesAsleep        string              `json:"minutesAsleep"`
	MinutesAwake         string              `json:"minutesAwake"`
	StagesSummary        []SleepStageSummary `json:"stagesSummary"`
}

type SleepStageSummary struct {
	Type    string `json:"type"`
	Minutes string `json:"minutes"`
	Count   string `json:"count"`
}

// Structs for data retrieval
type DailyActivity struct {
	ActivityDate      time.Time `json:"date"`
	Steps             *int64    `json:"steps"`
	DistanceMeters    *float64  `json:"distance_meters"`
	ActiveEnergyKcal  *float64  `json:"active_energy_kcal"`
	TotalCaloriesKcal *float64  `json:"total_calories_kcal"`
	ActiveMinutes     *float64  `json:"active_minutes"`
}

type ActivityTrendMetrics struct {
	TotalSteps              int64   `json:"total_steps"`
	AverageSteps            float64 `json:"average_steps"`
	TotalDistanceKm         float64 `json:"total_distance_km"`
	AverageDistanceKm       float64 `json:"average_distance_km"`
	TotalActiveEnergyKcal   float64 `json:"total_active_energy_kcal"`
	AverageActiveEnergyKcal float64 `json:"average_active_energy_kcal"`
}

type ActivityTrendComparison struct {
	StepsChangePercent        float64 `json:"steps_change_percent"`
	DistanceChangePercent     float64 `json:"distance_change_percent"`
	ActiveEnergyChangePercent float64 `json:"active_energy_change_percent"`
}

type ActivityTrendsResponse struct {
	Period     string                  `json:"period"`
	From       string                  `json:"from"`
	To         string                  `json:"to"`
	Current    ActivityTrendMetrics    `json:"current"`
	Previous   ActivityTrendMetrics    `json:"previous"`
	Comparison ActivityTrendComparison `json:"comparison"`
}

type DailySleepSession struct {
	SleepSessionID       int64             `json:"sleep_session_id"`
	GoogleDataPointID    string            `json:"google_data_point_id"`
	StartTime            time.Time         `json:"start_time"`
	EndTime              time.Time         `json:"end_time"`
	DurationMinutes      float64           `json:"duration_minutes"`
	SleepType            string            `json:"sleep_type"`
	IsNap                bool              `json:"is_nap"`
	IsMainSleep          bool              `json:"is_main_sleep"`
	Processed            bool              `json:"processed"`
	ManuallyEdited       bool              `json:"manually_edited"`
	StagesStatus         string            `json:"stages_status"`
	MinutesInSleepPeriod float64           `json:"minutes_in_sleep_period"`
	MinutesAfterWakeUp   float64           `json:"minutes_after_wake_up"`
	MinutesToFallAsleep  float64           `json:"minutes_to_fall_asleep"`
	MinutesAsleep        float64           `json:"minutes_asleep"`
	MinutesAwake         float64           `json:"minutes_awake"`
	Stages               []DailySleepStage `json:"stages"`
}

type DailySleepStage struct {
	ID              int64   `json:"id"`
	Stage           string  `json:"stage"`
	StartTime       UTCTime `json:"start_time"`
	EndTime         UTCTime `json:"end_time"`
	DurationMinutes float64 `json:"duration_minutes"`
}

type UTCTime struct {
	time.Time
}

type SleepHistorySession struct {
	SleepSessionID       int64     `json:"sleep_session_id"`
	StartTime            time.Time `json:"start_time"`
	EndTime              time.Time `json:"end_time"`
	DurationMinutes      float64   `json:"duration_minutes"`
	SleepType            string    `json:"sleep_type"`
	IsNap                bool      `json:"is_nap"`
	IsMainSleep          bool      `json:"is_main_sleep"`
	MinutesInSleepPeriod float64   `json:"minutes_in_sleep_period"`
	MinutesAfterWakeUp   float64   `json:"minutes_after_wake_up"`
	MinutesToFallAsleep  float64   `json:"minutes_to_fall_asleep"`
	MinutesAsleep        float64   `json:"minutes_asleep"`
	MinutesAwake         float64   `json:"minutes_awake"`
}

type SleepTrendsResponse struct {
	Period     string               `json:"period"`
	From       string               `json:"from"`
	To         string               `json:"to"`
	Current    SleepTrendMetrics    `json:"current"`
	Previous   SleepTrendMetrics    `json:"previous"`
	Comparison SleepTrendComparison `json:"comparison"`
}

type SleepTrendMetrics struct {
	AverageSleepDurationMinutes float64 `json:"average_sleep_duration_minutes"`
	AverageTimeAsleepMinutes    float64 `json:"average_time_asleep_minutes"`

	AverageDeepSleepMinutes  float64 `json:"average_deep_sleep_minutes"`
	AverageLightSleepMinutes float64 `json:"average_light_sleep_minutes"`
	AverageREMSleepMinutes   float64 `json:"average_rem_sleep_minutes"`
	AverageAwakeMinutes      float64 `json:"average_awake_minutes"`

	AverageBedtime  string `json:"average_bedtime"`
	AverageWakeTime string `json:"average_wake_time"`

	AverageNapDurationMinutes float64 `json:"average_nap_duration_minutes"`
	AverageTotalSleepMinutes  float64 `json:"average_total_sleep_minutes"`

	DaysWithSleep int `json:"days_with_sleep"`
}

type SleepTrendComparison struct {
	SleepDurationChangePercent float64 `json:"sleep_duration_change_percent"`
	TimeAsleepChangePercent    float64 `json:"time_asleep_change_percent"`

	DeepSleepChangePercent  float64 `json:"deep_sleep_change_percent"`
	LightSleepChangePercent float64 `json:"light_sleep_change_percent"`
	REMSleepChangePercent   float64 `json:"rem_sleep_change_percent"`

	TotalSleepChangePercent float64 `json:"total_sleep_change_percent"`
}

type DailySleepTrend struct {
	Date string `json:"date"`

	MainSleepDurationMinutes float64 `json:"main_sleep_duration_minutes"`
	TimeAsleepMinutes        float64 `json:"time_asleep_minutes"`

	DeepSleepMinutes  float64 `json:"deep_sleep_minutes"`
	LightSleepMinutes float64 `json:"light_sleep_minutes"`
	REMSleepMinutes   float64 `json:"rem_sleep_minutes"`
	AwakeMinutes      float64 `json:"awake_minutes"`

	NapDurationMinutes float64 `json:"nap_duration_minutes"`
	TotalSleepMinutes  float64 `json:"total_sleep_minutes"`

	Bedtime  string `json:"bedtime"`
	WakeTime string `json:"wake_time"`
}

// FetchDailyRollup retrieves a daily rollup for one Google Health data type.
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

		// Extend the end boundary by one day.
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

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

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

// SyncDailyActivityData synchronizes today's activity metrics from Google Health.
func (h *Handler) SyncDailyActivityData(ctx context.Context, userID int64) error {
	// 1. Obtain a valid Google Health access token.
	accessToken, err := h.GetValidAccessToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get Google Health access token: %w", err)
	}

	// 2. Calculate today's date in the Asia/Kolkata timezone.
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return fmt.Errorf("failed to load timezone: %w", err)
	}

	today := time.Now().In(loc)

	// 3. Initialize collected metrics.
	// nil means the metric was not available in the response.
	var (
		steps             *int64
		distanceMeters    *float64
		activeEnergyKcal  *float64
		totalCaloriesKcal *float64
		activeMinutes     *float64
		activityDate      time.Time
	)

	// 4. Fetch all five daily activity metrics.
	dataTypes := []string{
		"steps",
		"distance",
		"active-energy-burned",
		"total-calories",
		"active-minutes",
	}

	for _, dataType := range dataTypes {
		body, err := h.FetchHealthData(ctx, accessToken, dataType, "dailyRollUp", today)
		if err != nil {
			return fmt.Errorf("failed to fetch %s: %w", dataType, err)
		}

		var result DailyActivityResponse

		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("failed to parse %s response: %w", dataType, err)
		}

		// A missing rollup means no data was returned for this metric.
		if len(result.RollupDataPoints) == 0 {
			continue
		}

		point := result.RollupDataPoints[0]

		// Use the civil date returned by Google Health.
		if activityDate.IsZero() {
			date := point.CivilStartTime.Date

			activityDate = time.Date(date.Year, time.Month(date.Month), date.Day, 0, 0, 0, 0, time.UTC)
		}

		switch dataType {
		case "steps":
			if point.Steps.CountSum == "" {
				continue
			}

			value, err := strconv.ParseInt(point.Steps.CountSum, 10, 64)
			if err != nil {
				return fmt.Errorf("failed to parse steps count: %w", err)
			}

			steps = &value

		case "distance":
			if point.Distance.MillimetersSum == "" {
				continue
			}

			millimeters, err := strconv.ParseFloat(point.Distance.MillimetersSum, 64)
			if err != nil {
				return fmt.Errorf("failed to parse distance: %w", err)
			}

			// Convert millimeters to meters.
			meters := millimeters / 1000
			distanceMeters = &meters

		case "active-energy-burned":
			if point.ActiveEnergyBurned.KcalSum == nil {
				continue
			}

			value := *point.ActiveEnergyBurned.KcalSum
			activeEnergyKcal = &value

		case "total-calories":
			if point.TotalCalories.KcalSum == nil {
				continue
			}

			value := *point.TotalCalories.KcalSum
			totalCaloriesKcal = &value

		case "active-minutes":
			var totalMinutes int64
			hasMinutes := false

			// Sum the minutes across all returned activity levels.
			for _, activityLevel := range point.ActiveMinutes.ActiveMinutesRollupByActivityLevel {

				if activityLevel.ActiveMinutesSum == "" {
					continue
				}

				minutes, err := strconv.ParseInt(activityLevel.ActiveMinutesSum, 10, 64)
				if err != nil {
					return fmt.Errorf("failed to parse active minutes for %s: %w", activityLevel.ActivityLevel, err)
				}

				totalMinutes += minutes
				hasMinutes = true
			}

			if hasMinutes {
				value := float64(totalMinutes)
				activeMinutes = &value
			}
		}
	}

	// 5. Ensure at least one metric was returned.
	if activityDate.IsZero() {
		return fmt.Errorf("Google Health returned no daily activity data for %s", today.Format("2006-01-02"))
	}

	// 6. Save all collected metrics with one database call.
	err = h.Repo.UpsertDailyActivity(ctx, userID, activityDate, steps, distanceMeters, activeEnergyKcal, totalCaloriesKcal, activeMinutes)
	if err != nil {
		return fmt.Errorf("failed to save daily activity to database: %w", err)
	}

	return nil
}

func (h *Handler) SyncDailyVitalsData(ctx context.Context, userID int64) error {
	accessToken, err := h.GetValidAccessToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("get valid Google Health access token: %w", err)
	}

	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return fmt.Errorf("load timezone: %w", err)
	}

	today := time.Now().In(location)

	var restingHeartRate *float64
	var hrvMS *float64

	// 1. Fetch daily resting heart rate.
	response, err := h.FetchHealthData(ctx, accessToken, "daily-resting-heart-rate", "list", today)
	if err != nil {
		return fmt.Errorf("fetch daily resting heart rate: %w", err)
	}

	var restingHRResult DailyRestingHeartRateResponse
	if err := json.Unmarshal(response, &restingHRResult); err != nil {
		return fmt.Errorf("parse daily resting heart rate response: %w", err)
	}

	for _, point := range restingHRResult.DataPoints {
		value := point.DailyRestingHeartRate
		date := value.Date

		if date.Year == today.Year() &&
			date.Month == int(today.Month()) &&
			date.Day == today.Day() {

			bpm, err := strconv.ParseFloat(value.BeatsPerMinute, 64)
			if err != nil {
				return fmt.Errorf("parse resting heart rate: %w", err)
			}

			restingHeartRate = &bpm

			fmt.Printf("Today's resting heart rate: %.0f BPM\n", bpm)
			break
		}
	}

	if restingHeartRate == nil {
		fmt.Println("No resting heart rate data available for today")
	}

	// 2. Fetch daily HRV.
	hrvResponse, err := h.FetchHealthData(ctx, accessToken, "daily-heart-rate-variability", "list", today)
	if err != nil {
		return fmt.Errorf("fetch daily HRV: %w", err)
	}

	var hrvResult DailyHRVResponse
	if err := json.Unmarshal(hrvResponse, &hrvResult); err != nil {
		return fmt.Errorf("parse daily HRV response: %w", err)
	}

	for _, point := range hrvResult.DataPoints {
		value := point.DailyHeartRateVariability
		date := value.Date

		if date.Year == today.Year() &&
			date.Month == int(today.Month()) &&
			date.Day == today.Day() {

			// Google Health returns average HRV as a JSON number.
			if value.AverageHRVMilliseconds == nil {
				continue
			}

			hrv := *value.AverageHRVMilliseconds
			hrvMS = &hrv

			fmt.Printf("Today's average HRV: %.3f ms\n", hrv)
			break
		}
	}

	if hrvMS == nil {
		fmt.Println("No HRV data available for today")
	}

	// 3. Save the available metrics.
	// Zones are not being fetched yet. Passing nil preserves their
	// existing values through the procedure's COALESCE logic.
	if restingHeartRate != nil || hrvMS != nil {
		err = h.Repo.UpsertDailyVitals(ctx, userID, today, restingHeartRate, hrvMS, nil, nil, nil, nil, nil)
		if err != nil {
			return fmt.Errorf("save daily vitals: %w", err)
		}

		fmt.Println("Daily vitals saved successfully")
	} else {
		fmt.Println("No daily vitals data available to save")
	}

	return nil
}

func (h *Handler) SyncSleepData(ctx context.Context, userID int64) error {
	accessToken, err := h.GetValidAccessToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("get Google Health access token: %w", err)
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return fmt.Errorf("load timezone: %w", err)
	}

	today := time.Now().In(loc)

	response, err := h.FetchHealthData(ctx, accessToken, "sleep", "sleepYesterday", today)
	if err != nil {
		log.Printf("Failed to fetch Google Health sleep data: %v", err)
		return fmt.Errorf("fetch Google Health sleep data: %w", err)
	}

	//log.Printf("Raw Google Health sleep response: %s", string(response))

	var sleepResponse SleepResponse
	if err := json.Unmarshal(response, &sleepResponse); err != nil {
		return fmt.Errorf("parse Google Health sleep response: %w", err)
	}

	savedCount := 0

	for _, point := range sleepResponse.DataPoints {
		sleep := point.Sleep

		startTime, err := time.Parse(time.RFC3339, sleep.Interval.StartTime)
		if err != nil {
			return fmt.Errorf("parse sleep start time for %s: %w", point.Name, err)
		}

		endTime, err := time.Parse(time.RFC3339, sleep.Interval.EndTime)
		if err != nil {
			return fmt.Errorf("parse sleep end time for %s: %w", point.Name, err)
		}

		// Only process sessions that started yesterday (IST).
		sleepDate := startTime.In(loc).Format("2006-01-02")
		requestedDate := today.AddDate(0, 0, -1).Format("2006-01-02")

		if sleepDate != requestedDate {
			continue
		}

		durationMinutes := endTime.Sub(startTime).Minutes()

		minutesInSleepPeriod, err := strconv.ParseFloat(sleep.Summary.MinutesInSleepPeriod, 64)
		if err != nil {
			return fmt.Errorf("parse minutes in sleep period for %s: %w", point.Name, err)
		}

		minutesAfterWakeUp, err := strconv.ParseFloat(sleep.Summary.MinutesAfterWakeUp, 64)
		if err != nil {
			return fmt.Errorf("parse minutes after wake up for %s: %w", point.Name, err)
		}

		minutesToFallAsleep, err := strconv.ParseFloat(sleep.Summary.MinutesToFallAsleep, 64)
		if err != nil {
			return fmt.Errorf("parse minutes to fall asleep for %s: %w", point.Name, err)
		}

		minutesAsleep, err := strconv.ParseFloat(sleep.Summary.MinutesAsleep, 64)
		if err != nil {
			return fmt.Errorf("parse minutes asleep for %s: %w", point.Name, err)
		}

		minutesAwake, err := strconv.ParseFloat(sleep.Summary.MinutesAwake, 64)
		if err != nil {
			return fmt.Errorf("parse minutes awake for %s: %w", point.Name, err)
		}

		var stagesStatus string
		if sleep.Metadata.StagesStatus != "" {
			stagesStatus = sleep.Metadata.StagesStatus
		}

		sleepSessionID, err := h.Repo.UpsertSleepSession(ctx, userID, point.Name, startTime, endTime, durationMinutes, sleep.Type, sleep.Metadata.Nap, sleep.Metadata.MainSleep, sleep.Metadata.Processed, sleep.Metadata.ManuallyEdited, stagesStatus, sleep.Metadata.ExternalID, minutesInSleepPeriod, minutesAfterWakeUp, minutesToFallAsleep, minutesAsleep, minutesAwake)
		if err != nil {
			return fmt.Errorf("save sleep session %s: %w", point.Name, err)
		}

		// Save each individual sleep stage.
		for _, stage := range sleep.Stages {
			stageStartTime, err := time.Parse(time.RFC3339, stage.StartTime)
			if err != nil {
				return fmt.Errorf("parse sleep stage start time for session %s: %w", point.Name, err)
			}

			stageEndTime, err := time.Parse(time.RFC3339, stage.EndTime)
			if err != nil {
				return fmt.Errorf("parse sleep stage end time for session %s: %w", point.Name, err)
			}

			stageDurationMinutes := stageEndTime.Sub(stageStartTime).Minutes()
			_, err = h.Repo.UpsertSleepStage(ctx, sleepSessionID, stage.Type, stageStartTime, stageEndTime, stageDurationMinutes)
			if err != nil {
				return fmt.Errorf("save sleep stage for session %s: %w", point.Name, err)
			}
		}
		savedCount++
	}
	fmt.Printf("Total sessions returned by API: %d\n", len(sleepResponse.DataPoints))
	fmt.Printf("Sleep sessions saved: %d\n", savedCount)
	fmt.Printf("Next page token present: %t\n", sleepResponse.NextPageToken != "")

	return nil
}

func calculateActivityTrendMetrics(activities []DailyActivity) ActivityTrendMetrics {
	var metrics ActivityTrendMetrics

	var stepsDays, distanceDays, energyDays int

	for _, activity := range activities {
		if activity.Steps != nil {
			metrics.TotalSteps += *activity.Steps
			stepsDays++
		}
		if activity.DistanceMeters != nil {
			metrics.TotalDistanceKm += *activity.DistanceMeters / 1000
			distanceDays++
		}
		if activity.ActiveEnergyKcal != nil {
			metrics.TotalActiveEnergyKcal += *activity.ActiveEnergyKcal
			energyDays++
		}
	}

	if stepsDays > 0 {
		metrics.AverageSteps = float64(metrics.TotalSteps) / float64(stepsDays)
	}
	if distanceDays > 0 {
		metrics.AverageDistanceKm = metrics.TotalDistanceKm / float64(distanceDays)
	}
	if energyDays > 0 {
		metrics.AverageActiveEnergyKcal = metrics.TotalActiveEnergyKcal / float64(energyDays)
	}

	return metrics
}

func calculatePercentageChange(current, previous float64) float64 {
	if previous == 0 {
		return 0
	}

	return ((current - previous) / previous) * 100
}

func calculateActivityTrendComparison(current ActivityTrendMetrics, previous ActivityTrendMetrics) ActivityTrendComparison {

	return ActivityTrendComparison{
		StepsChangePercent:        calculatePercentageChange(float64(current.TotalSteps), float64(previous.TotalSteps)),
		DistanceChangePercent:     calculatePercentageChange(current.TotalDistanceKm, previous.TotalDistanceKm),
		ActiveEnergyChangePercent: calculatePercentageChange(current.TotalActiveEnergyKcal, previous.TotalActiveEnergyKcal),
	}
}

func CalculateSleepTrends(currentSessions []DailySleepSession, previousSessions []DailySleepSession, period string, fromDate time.Time, toDate time.Time) (*SleepTrendsResponse, error) {

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("failed to load timezone: %w", err)
	}

	if fromDate.After(toDate) {
		return nil, fmt.Errorf("from date cannot be after to date")
	}

	// Calculate metrics independently for each period.
	calculateMetrics := func(sessions []DailySleepSession) SleepTrendMetrics {

		type dailySleep struct {
			mainDuration float64
			timeAsleep   float64

			deepSleep  float64
			lightSleep float64
			remSleep   float64
			awake      float64

			napDuration float64
			totalSleep  float64

			bedtime  time.Time
			wakeTime time.Time

			hasMainSleep bool
			hasNap       bool
		}

		dailyMap := make(map[string]*dailySleep)

		// Group sessions by their IST start date.
		for _, session := range sessions {

			startTime := session.StartTime.UTC().In(loc)
			endTime := session.EndTime.UTC().In(loc)

			date := startTime.Format("2006-01-02")

			if dailyMap[date] == nil {
				dailyMap[date] = &dailySleep{}
			}

			daily := dailyMap[date]

			// Handle naps separately.
			if session.IsNap {
				daily.napDuration += session.MinutesAsleep
				daily.totalSleep += session.MinutesAsleep
				daily.hasNap = true
				continue
			}

			if !session.IsMainSleep {
				continue
			}

			daily.mainDuration += session.DurationMinutes
			daily.timeAsleep += session.MinutesAsleep
			daily.totalSleep += session.MinutesAsleep
			daily.hasMainSleep = true

			// Aggregate sleep stages.
			for _, stage := range session.Stages {
				switch stage.Stage {
				case "DEEP":
					daily.deepSleep += stage.DurationMinutes

				case "LIGHT":
					daily.lightSleep += stage.DurationMinutes

				case "REM":
					daily.remSleep += stage.DurationMinutes

				case "AWAKE":
					daily.awake += stage.DurationMinutes
				}
			}

			// Find earliest bedtime.
			if daily.bedtime.IsZero() || startTime.Before(daily.bedtime) {
				daily.bedtime = startTime
			}

			// Find latest wake-up time.
			if daily.wakeTime.IsZero() || endTime.After(daily.wakeTime) {
				daily.wakeTime = endTime
			}
		}

		var metrics SleepTrendMetrics

		var (
			mainSleepDays int
			sleepDays     int

			totalMainDuration float64
			totalTimeAsleep   float64

			totalDeepSleep  float64
			totalLightSleep float64
			totalREMSleep   float64
			totalAwake      float64

			totalNapDuration float64
			totalSleep       float64

			bedtimes  []float64
			wakeTimes []float64
		)

		// Aggregate daily metrics.
		for _, daily := range dailyMap {

			if daily.hasMainSleep {
				mainSleepDays++

				totalMainDuration += daily.mainDuration
				totalTimeAsleep += daily.timeAsleep

				totalDeepSleep += daily.deepSleep
				totalLightSleep += daily.lightSleep
				totalREMSleep += daily.remSleep
				totalAwake += daily.awake

				if !daily.bedtime.IsZero() {
					minutes := float64(daily.bedtime.Hour()*60 + daily.bedtime.Minute())
					bedtimes = append(bedtimes, minutes)
				}

				if !daily.wakeTime.IsZero() {
					minutes := float64(daily.wakeTime.Hour()*60 + daily.wakeTime.Minute())
					wakeTimes = append(wakeTimes, minutes)
				}
			}

			if daily.hasMainSleep || daily.hasNap {
				sleepDays++

				totalNapDuration += daily.napDuration
				totalSleep += daily.totalSleep
			}
		}

		// Calculate main-sleep averages.
		if mainSleepDays > 0 {
			days := float64(mainSleepDays)

			metrics.AverageSleepDurationMinutes =
				totalMainDuration / days

			metrics.AverageTimeAsleepMinutes =
				totalTimeAsleep / days

			metrics.AverageDeepSleepMinutes =
				totalDeepSleep / days

			metrics.AverageLightSleepMinutes =
				totalLightSleep / days

			metrics.AverageREMSleepMinutes =
				totalREMSleep / days

			metrics.AverageAwakeMinutes =
				totalAwake / days

			metrics.AverageBedtime =
				calculateAverageTime(bedtimes)

			metrics.AverageWakeTime =
				calculateAverageTime(wakeTimes)
		}

		// Calculate nap and total-sleep averages.
		if sleepDays > 0 {
			days := float64(sleepDays)

			metrics.AverageNapDurationMinutes =
				totalNapDuration / days

			metrics.AverageTotalSleepMinutes =
				totalSleep / days
		}

		metrics.DaysWithSleep = sleepDays

		return metrics
	}

	// Calculate current and previous period metrics.
	current := calculateMetrics(currentSessions)
	previous := calculateMetrics(previousSessions)

	// Calculate percentage changes.
	comparison := SleepTrendComparison{
		SleepDurationChangePercent: calculatePercentageChange(current.AverageSleepDurationMinutes, previous.AverageSleepDurationMinutes),

		TimeAsleepChangePercent: calculatePercentageChange(current.AverageTimeAsleepMinutes, previous.AverageTimeAsleepMinutes),

		DeepSleepChangePercent: calculatePercentageChange(current.AverageDeepSleepMinutes, previous.AverageDeepSleepMinutes),

		LightSleepChangePercent: calculatePercentageChange(current.AverageLightSleepMinutes, previous.AverageLightSleepMinutes),

		REMSleepChangePercent: calculatePercentageChange(current.AverageREMSleepMinutes, previous.AverageREMSleepMinutes),

		TotalSleepChangePercent: calculatePercentageChange(current.AverageTotalSleepMinutes, previous.AverageTotalSleepMinutes),
	}

	return &SleepTrendsResponse{
		Period:     period,
		From:       fromDate.In(loc).Format("2006-01-02"),
		To:         toDate.In(loc).Format("2006-01-02"),
		Current:    current,
		Previous:   previous,
		Comparison: comparison,
	}, nil
}

func calculateAverageTime(times []float64) string {
	if len(times) == 0 {
		return ""
	}

	var sinSum float64
	var cosSum float64

	for _, minutes := range times {
		angle := minutes * 2 * math.Pi / 1440

		sinSum += math.Sin(angle)
		cosSum += math.Cos(angle)
	}

	averageAngle := math.Atan2(sinSum, cosSum)

	if averageAngle < 0 {
		averageAngle += 2 * math.Pi
	}

	averageMinutes := int(math.Round(averageAngle*1440/(2*math.Pi))) % 1440

	hour := averageMinutes / 60
	minute := averageMinutes % 60

	return fmt.Sprintf("%02d:%02d", hour, minute)
}

func (t *UTCTime) UnmarshalJSON(data []byte) error {
	value := strings.Trim(string(data), `"`)

	parsedTime, err := time.Parse("2006-01-02T15:04:05", value)
	if err != nil {
		return err
	}

	t.Time = parsedTime.UTC()
	return nil
}
