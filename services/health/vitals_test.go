package health

import (
	"math"
	"testing"
)

func TestCalculateVitalsTrendMetricsSkipsMissingValues(t *testing.T) {
	restingHeartRate := 60.0
	hrv := 40.0
	zoneOneFirst := 10.0
	zoneOneSecond := 20.0

	metrics := calculateVitalsTrendMetrics([]DailyVitals{
		{
			RestingHeartRateBPM:   &restingHeartRate,
			HRVMS:                 &hrv,
			HeartRateZone1Minutes: &zoneOneFirst,
		},
		{
			HeartRateZone1Minutes: &zoneOneSecond,
		},
	})

	if metrics.DaysWithVitals != 2 {
		t.Fatalf("DaysWithVitals = %d, want 2", metrics.DaysWithVitals)
	}
	if metrics.AverageRestingHeartRateBPM != 60 {
		t.Errorf("AverageRestingHeartRateBPM = %v, want 60", metrics.AverageRestingHeartRateBPM)
	}
	if metrics.AverageHRVMS != 40 {
		t.Errorf("AverageHRVMS = %v, want 40", metrics.AverageHRVMS)
	}
	if metrics.AverageHeartRateZone1Minutes != 15 {
		t.Errorf("AverageHeartRateZone1Minutes = %v, want 15", metrics.AverageHeartRateZone1Minutes)
	}
}

func TestCalculateVitalsTrendComparisonUsesMetricAverages(t *testing.T) {
	current := VitalsTrendMetrics{AverageRestingHeartRateBPM: 66, AverageHRVMS: 45}
	previous := VitalsTrendMetrics{AverageRestingHeartRateBPM: 60, AverageHRVMS: 0}

	comparison := calculateVitalsTrendComparison(current, previous)

	if math.Abs(comparison.RestingHeartRateChangePercent-10) > 0.0001 {
		t.Errorf("RestingHeartRateChangePercent = %v, want 10", comparison.RestingHeartRateChangePercent)
	}
	if comparison.HRVChangePercent != 0 {
		t.Errorf("HRVChangePercent = %v, want 0 when previous average is zero", comparison.HRVChangePercent)
	}
}
