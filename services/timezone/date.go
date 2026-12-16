package timezone

import (
	"fmt"
	"strings"
	"time"
)

func CurrentDateInTimezone(name string, now time.Time) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("time zone is required")
	}

	location, err := time.LoadLocation(name)
	if err != nil {
		return "", fmt.Errorf("invalid time zone %q: %w", name, err)
	}

	return now.In(location).Format("2006-01-02"), nil
}
