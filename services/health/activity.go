package health

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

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

// SyncDailyActivityData synchronizes today's activity metrics from Google Health.
func (h *Handler) SyncDailyActivityData(ctx context.Context, userID int64) error {
	accessToken, err := h.GetValidAccessToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get Google Health access token: %w", err)
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return fmt.Errorf("failed to load timezone: %w", err)
	}

	today := time.Now().In(loc)
	var (
		steps             *int64
		distanceMeters    *float64
		activeEnergyKcal  *float64
		totalCaloriesKcal *float64
		activeMinutes     *float64
		activityDate      time.Time
	)

	dataTypes := []string{
		"steps",
		"distance",
		"active-energy-burned",
		"total-calories",
		"active-minutes",
	}

	for _, dataType := range dataTypes {
		body, refreshedToken, err := h.FetchHealthDataWithRetry(
			ctx,
			userID,
			accessToken,
			dataType,
			"dailyRollUp",
			today,
		)
		if err != nil {
			return fmt.Errorf("failed to fetch %s: %w", dataType, err)
		}
		accessToken = refreshedToken

		var result DailyActivityResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("failed to parse %s response: %w", dataType, err)
		}
		if len(result.RollupDataPoints) == 0 {
			continue
		}

		point := result.RollupDataPoints[0]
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

	if activityDate.IsZero() {
		return fmt.Errorf("Google Health returned no daily activity data for %s", today.Format("2006-01-02"))
	}

	if err := h.Repo.UpsertDailyActivity(ctx, userID, activityDate, steps, distanceMeters, activeEnergyKcal, totalCaloriesKcal, activeMinutes); err != nil {
		return fmt.Errorf("failed to save daily activity to database: %w", err)
	}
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

func calculateActivityTrendComparison(current, previous ActivityTrendMetrics) ActivityTrendComparison {
	return ActivityTrendComparison{
		StepsChangePercent:        calculatePercentageChange(float64(current.TotalSteps), float64(previous.TotalSteps)),
		DistanceChangePercent:     calculatePercentageChange(current.TotalDistanceKm, previous.TotalDistanceKm),
		ActiveEnergyChangePercent: calculatePercentageChange(current.TotalActiveEnergyKcal, previous.TotalActiveEnergyKcal),
	}
}

func calculatePercentageChange(current, previous float64) float64 {
	if previous == 0 {
		return 0
	}
	return ((current - previous) / previous) * 100
}
