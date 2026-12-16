package health

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type DailyVitals struct {
	VitalDate             time.Time `json:"date"`
	RestingHeartRateBPM   *float64  `json:"resting_heart_rate_bpm"`
	HRVMS                 *float64  `json:"hrv_ms"`
	HeartRateZone1Minutes *float64  `json:"heart_rate_zone_1_minutes"`
	HeartRateZone2Minutes *float64  `json:"heart_rate_zone_2_minutes"`
	HeartRateZone3Minutes *float64  `json:"heart_rate_zone_3_minutes"`
	HeartRateZone4Minutes *float64  `json:"heart_rate_zone_4_minutes"`
	HeartRateZone5Minutes *float64  `json:"heart_rate_zone_5_minutes"`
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

	AverageHRVMilliseconds     *float64 `json:"averageHeartRateVariabilityMilliseconds"`
	DeepSleepRMSSDMilliseconds *float64 `json:"deepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds"`
}

type DailyHeartRateZoneRollupResponse struct {
	RollupDataPoints []DailyHeartRateZoneRollupDataPoint `json:"rollupDataPoints"`
}

type DailyHeartRateZoneRollupDataPoint struct {
	CivilStartTime struct {
		Date struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
		} `json:"date"`
	} `json:"civilStartTime"`

	TimeInHeartRateZone *TimeInHeartRateZoneRollupValue `json:"timeInHeartRateZone"`
}

type TimeInHeartRateZoneRollupValue struct {
	TimeInHeartRateZones []HeartRateZoneDuration `json:"timeInHeartRateZones"`
}

type HeartRateZoneDuration struct {
	HeartRateZone string `json:"heartRateZone"`
	Duration      string `json:"duration"`
}

type VitalsTrendMetrics struct {
	AverageRestingHeartRateBPM   float64 `json:"average_resting_heart_rate_bpm"`
	AverageHRVMS                 float64 `json:"average_hrv_ms"`
	AverageHeartRateZone1Minutes float64 `json:"average_heart_rate_zone_1_minutes"`
	AverageHeartRateZone2Minutes float64 `json:"average_heart_rate_zone_2_minutes"`
	AverageHeartRateZone3Minutes float64 `json:"average_heart_rate_zone_3_minutes"`
	AverageHeartRateZone4Minutes float64 `json:"average_heart_rate_zone_4_minutes"`
	AverageHeartRateZone5Minutes float64 `json:"average_heart_rate_zone_5_minutes"`
	DaysWithVitals               int     `json:"days_with_vitals"`
}

type VitalsTrendComparison struct {
	RestingHeartRateChangePercent float64 `json:"resting_heart_rate_change_percent"`
	HRVChangePercent              float64 `json:"hrv_change_percent"`
	HeartRateZone1ChangePercent   float64 `json:"heart_rate_zone_1_change_percent"`
	HeartRateZone2ChangePercent   float64 `json:"heart_rate_zone_2_change_percent"`
	HeartRateZone3ChangePercent   float64 `json:"heart_rate_zone_3_change_percent"`
	HeartRateZone4ChangePercent   float64 `json:"heart_rate_zone_4_change_percent"`
	HeartRateZone5ChangePercent   float64 `json:"heart_rate_zone_5_change_percent"`
}

type VitalsTrendsResponse struct {
	Period     string                `json:"period"`
	From       string                `json:"from"`
	To         string                `json:"to"`
	Current    VitalsTrendMetrics    `json:"current"`
	Previous   VitalsTrendMetrics    `json:"previous"`
	Comparison VitalsTrendComparison `json:"comparison"`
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
	var restingHeartRate, hrvMS *float64

	response, refreshedToken, err := h.FetchHealthDataWithRetry(
		ctx,
		userID,
		accessToken,
		"daily-resting-heart-rate",
		"list",
		today,
	)
	if err != nil {
		return fmt.Errorf("fetch daily resting heart rate: %w", err)
	}
	accessToken = refreshedToken

	var restingHRResult DailyRestingHeartRateResponse
	if err := json.Unmarshal(response, &restingHRResult); err != nil {
		return fmt.Errorf("parse daily resting heart rate response: %w", err)
	}

	for _, point := range restingHRResult.DataPoints {
		value := point.DailyRestingHeartRate
		date := value.Date
		if date.Year == today.Year() && date.Month == int(today.Month()) && date.Day == today.Day() {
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

	hrvResponse, _, err := h.FetchHealthDataWithRetry(
		ctx,
		userID,
		accessToken,
		"daily-heart-rate-variability",
		"list",
		today,
	)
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
		if date.Year == today.Year() && date.Month == int(today.Month()) && date.Day == today.Day() {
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

	zoneResponse, _, err := h.FetchHealthDataWithRetry(
		ctx,
		userID,
		accessToken,
		"time-in-heart-rate-zone",
		"dailyRollUp",
		today,
	)
	if err != nil {
		return fmt.Errorf("fetch daily heart rate zones: %w", err)
	}

	zoneMinutes, err := parseHeartRateZoneMinutes(zoneResponse, today)
	if err != nil {
		return fmt.Errorf("parse daily heart rate zones: %w", err)
	}

	hasZoneData := false
	for _, minutes := range zoneMinutes {
		if minutes != nil {
			hasZoneData = true
			break
		}
	}

	if restingHeartRate != nil || hrvMS != nil || hasZoneData {
		if err := h.Repo.UpsertDailyVitals(
			ctx,
			userID,
			today,
			restingHeartRate,
			hrvMS,
			zoneMinutes[0],
			zoneMinutes[1],
			zoneMinutes[2],
			zoneMinutes[3],
			zoneMinutes[4],
		); err != nil {
			return fmt.Errorf("save daily vitals: %w", err)
		}
		fmt.Println("Daily vitals saved successfully")
	} else {
		fmt.Println("No daily vitals data available to save")
	}

	return nil
}

func parseHeartRateZoneMinutes(response []byte, today time.Time) ([5]*float64, error) {
	var zones [5]*float64
	var result DailyHeartRateZoneRollupResponse

	if err := json.Unmarshal(response, &result); err != nil {
		return zones, err
	}

	zoneIndexes := map[string]int{
		"LIGHT":    0,
		"MODERATE": 1,
		"VIGOROUS": 2,
		"PEAK":     3,
	}

	for _, point := range result.RollupDataPoints {
		date := point.CivilStartTime.Date
		if date.Year != today.Year() || date.Month != int(today.Month()) || date.Day != today.Day() {
			continue
		}
		if point.TimeInHeartRateZone == nil {
			continue
		}

		for _, zone := range point.TimeInHeartRateZone.TimeInHeartRateZones {
			index, ok := zoneIndexes[zone.HeartRateZone]
			if !ok {
				continue
			}

			duration, err := time.ParseDuration(zone.Duration)
			if err != nil {
				return zones, fmt.Errorf("parse %s duration: %w", zone.HeartRateZone, err)
			}

			minutes := duration.Minutes()
			if zones[index] != nil {
				minutes += *zones[index]
			}
			zones[index] = &minutes
		}
	}

	return zones, nil
}

func calculateVitalsTrendMetrics(vitals []DailyVitals) VitalsTrendMetrics {
	average := func(value func(DailyVitals) *float64) float64 {
		var total float64
		var count int
		for _, vital := range vitals {
			if metric := value(vital); metric != nil {
				total += *metric
				count++
			}
		}
		if count == 0 {
			return 0
		}
		return total / float64(count)
	}

	return VitalsTrendMetrics{
		AverageRestingHeartRateBPM:   average(func(v DailyVitals) *float64 { return v.RestingHeartRateBPM }),
		AverageHRVMS:                 average(func(v DailyVitals) *float64 { return v.HRVMS }),
		AverageHeartRateZone1Minutes: average(func(v DailyVitals) *float64 { return v.HeartRateZone1Minutes }),
		AverageHeartRateZone2Minutes: average(func(v DailyVitals) *float64 { return v.HeartRateZone2Minutes }),
		AverageHeartRateZone3Minutes: average(func(v DailyVitals) *float64 { return v.HeartRateZone3Minutes }),
		AverageHeartRateZone4Minutes: average(func(v DailyVitals) *float64 { return v.HeartRateZone4Minutes }),
		AverageHeartRateZone5Minutes: average(func(v DailyVitals) *float64 { return v.HeartRateZone5Minutes }),
		DaysWithVitals:               len(vitals),
	}
}

func calculateVitalsTrendComparison(current, previous VitalsTrendMetrics) VitalsTrendComparison {
	return VitalsTrendComparison{
		RestingHeartRateChangePercent: calculatePercentageChange(current.AverageRestingHeartRateBPM, previous.AverageRestingHeartRateBPM),
		HRVChangePercent:              calculatePercentageChange(current.AverageHRVMS, previous.AverageHRVMS),
		HeartRateZone1ChangePercent:   calculatePercentageChange(current.AverageHeartRateZone1Minutes, previous.AverageHeartRateZone1Minutes),
		HeartRateZone2ChangePercent:   calculatePercentageChange(current.AverageHeartRateZone2Minutes, previous.AverageHeartRateZone2Minutes),
		HeartRateZone3ChangePercent:   calculatePercentageChange(current.AverageHeartRateZone3Minutes, previous.AverageHeartRateZone3Minutes),
		HeartRateZone4ChangePercent:   calculatePercentageChange(current.AverageHeartRateZone4Minutes, previous.AverageHeartRateZone4Minutes),
		HeartRateZone5ChangePercent:   calculatePercentageChange(current.AverageHeartRateZone5Minutes, previous.AverageHeartRateZone5Minutes),
	}
}
