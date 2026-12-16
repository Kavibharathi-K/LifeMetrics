package health

import (
	"testing"
	"time"
)

func TestParseHeartRateZoneMinutesPreservesMissingZones(t *testing.T) {
	response := []byte(`{
		"rollupDataPoints": [{
			"civilStartTime": {"date": {"year": 2025, "month": 1, "day": 3}},
			"timeInHeartRateZone": {
				"timeInHeartRateZones": [
					{"heartRateZone": "LIGHT", "duration": "600s"},
					{"heartRateZone": "MODERATE", "duration": "0s"},
					{"heartRateZone": "VIGOROUS", "duration": "90s"},
					{"heartRateZone": "HEART_RATE_ZONE_TYPE_UNSPECIFIED", "duration": "30s"}
				]
			}
		}]
	}`)
	today := time.Date(2025, time.January, 3, 12, 0, 0, 0, time.UTC)

	zones, err := parseHeartRateZoneMinutes(response, today)
	if err != nil {
		t.Fatal(err)
	}

	if zones[0] == nil || *zones[0] != 10 {
		t.Fatalf("expected 10 minutes for zone 1, got %v", zones[0])
	}
	if zones[1] == nil || *zones[1] != 0 {
		t.Fatalf("expected explicit zero for zone 2, got %v", zones[1])
	}
	if zones[2] == nil || *zones[2] != 1.5 {
		t.Fatalf("expected 1.5 minutes for zone 3, got %v", zones[2])
	}
	if zones[3] != nil || zones[4] != nil {
		t.Fatalf("expected absent zones to remain nil, got %v and %v", zones[3], zones[4])
	}
}

func TestParseHeartRateZoneMinutesIgnoresOtherDates(t *testing.T) {
	response := []byte(`{
		"rollupDataPoints": [{
			"civilStartTime": {"date": {"year": 2025, "month": 1, "day": 2}},
			"timeInHeartRateZone": {
				"timeInHeartRateZones": [
					{"heartRateZone": "LIGHT", "duration": "600s"}
				]
			}
		}]
	}`)
	today := time.Date(2025, time.January, 3, 12, 0, 0, 0, time.UTC)

	zones, err := parseHeartRateZoneMinutes(response, today)
	if err != nil {
		t.Fatal(err)
	}

	for index, zone := range zones {
		if zone != nil {
			t.Errorf("expected zone %d to be nil, got %v", index+1, *zone)
		}
	}
}
