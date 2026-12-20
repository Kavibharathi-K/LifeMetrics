package health

import (
	"testing"
	"time"
)

func TestCalculateSleepTrendsExcludesNaps(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 12, 19, 22, 5, 0, 0, loc)
	mainSleep := DailySleepSession{
		StartTime:       start,
		EndTime:         start.Add(6*time.Hour + 46*time.Minute),
		DurationMinutes: 406,
		MinutesAsleep:   402,
		IsMainSleep:     true,
		IsNap:           false,
	}

	napStart := time.Date(2026, 12, 19, 14, 26, 0, 0, loc)
	nap := DailySleepSession{
		StartTime:       napStart,
		EndTime:         napStart.Add(30 * time.Minute),
		DurationMinutes: 30,
		MinutesAsleep:   30,
		IsMainSleep:     false,
		IsNap:           true,
	}

	from := time.Date(2026, 12, 19, 0, 0, 0, 0, loc)
	to := time.Date(2026, 12, 19, 0, 0, 0, 0, loc)
	result, err := CalculateSleepTrends(
		[]DailySleepSession{mainSleep, nap},
		nil,
		"week",
		from,
		to,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Current.AverageTimeAsleepMinutes != 402 {
		t.Fatalf("AverageTimeAsleepMinutes = %.2f, want 402", result.Current.AverageTimeAsleepMinutes)
	}
	if result.Current.AverageSleepDurationMinutes != 406 {
		t.Fatalf("AverageSleepDurationMinutes = %.2f, want 406", result.Current.AverageSleepDurationMinutes)
	}
	if result.Current.AverageNapDurationMinutes != 0 {
		t.Fatalf("AverageNapDurationMinutes = %.2f, want 0", result.Current.AverageNapDurationMinutes)
	}
	if result.Current.AverageTotalSleepMinutes != 402 {
		t.Fatalf("AverageTotalSleepMinutes = %.2f, want 402", result.Current.AverageTotalSleepMinutes)
	}
	if result.Current.DaysWithSleep != 1 {
		t.Fatalf("DaysWithSleep = %d, want 1", result.Current.DaysWithSleep)
	}
}
