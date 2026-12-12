package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"
)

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
	response, _, err := h.FetchHealthDataWithRetry(
		ctx,
		userID,
		accessToken,
		"sleep",
		"sleepYesterday",
		today,
	)
	if err != nil {
		log.Printf("Failed to fetch Google Health sleep data: %v", err)
		return fmt.Errorf("fetch Google Health sleep data: %w", err)
	}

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

		stagesStatus := sleep.Metadata.StagesStatus
		sleepSessionID, err := h.Repo.UpsertSleepSession(ctx, userID, point.Name, startTime, endTime, durationMinutes, sleep.Type, sleep.Metadata.Nap, sleep.Metadata.MainSleep, sleep.Metadata.Processed, sleep.Metadata.ManuallyEdited, stagesStatus, sleep.Metadata.ExternalID, minutesInSleepPeriod, minutesAfterWakeUp, minutesToFallAsleep, minutesAsleep, minutesAwake)
		if err != nil {
			return fmt.Errorf("save sleep session %s: %w", point.Name, err)
		}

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
			if _, err := h.Repo.UpsertSleepStage(ctx, sleepSessionID, stage.Type, stageStartTime, stageEndTime, stageDurationMinutes); err != nil {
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

func CalculateSleepTrends(currentSessions, previousSessions []DailySleepSession, period string, fromDate, toDate time.Time) (*SleepTrendsResponse, error) {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("failed to load timezone: %w", err)
	}
	if fromDate.After(toDate) {
		return nil, fmt.Errorf("from date cannot be after to date")
	}

	calculateMetrics := func(sessions []DailySleepSession) SleepTrendMetrics {
		type dailySleep struct {
			mainDuration float64
			timeAsleep   float64
			deepSleep    float64
			lightSleep   float64
			remSleep     float64
			awake        float64
			napDuration  float64
			totalSleep   float64
			bedtime      time.Time
			wakeTime     time.Time
			hasMainSleep bool
			hasNap       bool
		}

		dailyMap := make(map[string]*dailySleep)
		for _, session := range sessions {
			startTime := session.StartTime.UTC().In(loc)
			endTime := session.EndTime.UTC().In(loc)
			date := startTime.Format("2006-01-02")
			if dailyMap[date] == nil {
				dailyMap[date] = &dailySleep{}
			}
			daily := dailyMap[date]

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

			if daily.bedtime.IsZero() || startTime.Before(daily.bedtime) {
				daily.bedtime = startTime
			}
			if daily.wakeTime.IsZero() || endTime.After(daily.wakeTime) {
				daily.wakeTime = endTime
			}
		}

		var metrics SleepTrendMetrics
		var (
			mainSleepDays     int
			sleepDays         int
			totalMainDuration float64
			totalTimeAsleep   float64
			totalDeepSleep    float64
			totalLightSleep   float64
			totalREMSleep     float64
			totalAwake        float64
			totalNapDuration  float64
			totalSleep        float64
			bedtimes          []float64
			wakeTimes         []float64
		)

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
					bedtimes = append(bedtimes, float64(daily.bedtime.Hour()*60+daily.bedtime.Minute()))
				}
				if !daily.wakeTime.IsZero() {
					wakeTimes = append(wakeTimes, float64(daily.wakeTime.Hour()*60+daily.wakeTime.Minute()))
				}
			}
			if daily.hasMainSleep || daily.hasNap {
				sleepDays++
				totalNapDuration += daily.napDuration
				totalSleep += daily.totalSleep
			}
		}

		if mainSleepDays > 0 {
			days := float64(mainSleepDays)
			metrics.AverageSleepDurationMinutes = totalMainDuration / days
			metrics.AverageTimeAsleepMinutes = totalTimeAsleep / days
			metrics.AverageDeepSleepMinutes = totalDeepSleep / days
			metrics.AverageLightSleepMinutes = totalLightSleep / days
			metrics.AverageREMSleepMinutes = totalREMSleep / days
			metrics.AverageAwakeMinutes = totalAwake / days
			metrics.AverageBedtime = calculateAverageTime(bedtimes)
			metrics.AverageWakeTime = calculateAverageTime(wakeTimes)
		}
		if sleepDays > 0 {
			days := float64(sleepDays)
			metrics.AverageNapDurationMinutes = totalNapDuration / days
			metrics.AverageTotalSleepMinutes = totalSleep / days
		}
		metrics.DaysWithSleep = sleepDays
		return metrics
	}

	current := calculateMetrics(currentSessions)
	previous := calculateMetrics(previousSessions)
	comparison := SleepTrendComparison{
		SleepDurationChangePercent: calculatePercentageChange(current.AverageSleepDurationMinutes, previous.AverageSleepDurationMinutes),
		TimeAsleepChangePercent:    calculatePercentageChange(current.AverageTimeAsleepMinutes, previous.AverageTimeAsleepMinutes),
		DeepSleepChangePercent:     calculatePercentageChange(current.AverageDeepSleepMinutes, previous.AverageDeepSleepMinutes),
		LightSleepChangePercent:    calculatePercentageChange(current.AverageLightSleepMinutes, previous.AverageLightSleepMinutes),
		REMSleepChangePercent:      calculatePercentageChange(current.AverageREMSleepMinutes, previous.AverageREMSleepMinutes),
		TotalSleepChangePercent:    calculatePercentageChange(current.AverageTotalSleepMinutes, previous.AverageTotalSleepMinutes),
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

	var sinSum, cosSum float64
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
	return fmt.Sprintf("%02d:%02d", averageMinutes/60, averageMinutes%60)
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
