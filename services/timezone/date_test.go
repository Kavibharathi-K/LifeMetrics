package timezone

import (
	"testing"
	"time"
)

func TestCurrentDateInTimezoneUsesLocalCalendarDate(t *testing.T) {
	now := time.Date(2025, time.January, 1, 2, 30, 0, 0, time.UTC)

	date, err := CurrentDateInTimezone("America/Los_Angeles", now)
	if err != nil {
		t.Fatal(err)
	}

	if date != "2024-12-31" {
		t.Fatalf("expected local date 2024-12-31, got %s", date)
	}
}

func TestCurrentDateInTimezoneRejectsInvalidZone(t *testing.T) {
	if _, err := CurrentDateInTimezone("Not/A_Timezone", time.Now()); err == nil {
		t.Fatal("expected invalid timezone error")
	}
}
