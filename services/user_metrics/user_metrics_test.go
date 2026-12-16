package user_metrics

import "testing"

func TestCalculateMaintenanceCaloriesNormalizesGender(t *testing.T) {
	tests := []struct {
		name   string
		gender string
		want   int
	}{
		{name: "form title case male", gender: "Male", want: 1978},
		{name: "lowercase female", gender: "female", want: 1779},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := CalculateMaintenanceCalories(30, test.gender, 175, 70, "sedentary")
			if got != test.want {
				t.Fatalf("expected %d calories, got %d", test.want, got)
			}
		})
	}
}
