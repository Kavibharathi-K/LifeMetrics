package health

import (
	"os"
	"strings"
	"testing"
)

func TestSleepStageUpsertHasMatchingUniqueConstraint(t *testing.T) {
	procedure, err := os.ReadFile("../../migrations/procs/health_sleep_stage_upsert.sql")
	if err != nil {
		t.Fatal(err)
	}

	procedureSQL := string(procedure)
	if !strings.Contains(procedureSQL, "ON CONFLICT (") ||
		!strings.Contains(procedureSQL, "sleep_session_id") ||
		!strings.Contains(procedureSQL, "start_time") ||
		!strings.Contains(procedureSQL, "end_time") {
		t.Fatalf("sleep stage upsert is missing the expected conflict columns")
	}

	migration, err := os.ReadFile("../../migrations/tables/025_add_sleep_stage_unique_constraint.sql")
	if err != nil {
		t.Fatal(err)
	}

	migrationSQL := string(migration)
	if !strings.Contains(migrationSQL, "UNIQUE (sleep_session_id, start_time, end_time)") {
		t.Fatalf("sleep stage migration is missing the matching unique constraint")
	}
}
