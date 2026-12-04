package health

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Kavibharathi-K/lifemetrics/services/auth"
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

func (h *Handler) GetDailyVitals(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	dateParam := r.URL.Query().Get("date")
	if dateParam == "" {
		http.Error(w, "date query parameter is required", http.StatusBadRequest)
		return
	}

	vitalDate, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		http.Error(w, "Invalid date format. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	vitals, err := h.Repo.GetDailyVitals(r.Context(), userID, vitalDate, vitalDate)
	if err != nil {
		log.Printf("Failed to get daily vitals for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve daily vitals", http.StatusInternalServerError)
		return
	}

	if len(vitals) == 0 {
		http.Error(w, "No vitals data found for the requested date", http.StatusNotFound)
		return
	}

	writeVitalsJSON(w, http.StatusOK, vitals[0])
}

func (h *Handler) GetVitalsHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	fromParam := r.URL.Query().Get("from")
	toParam := r.URL.Query().Get("to")
	if fromParam == "" || toParam == "" {
		http.Error(w, "Both from and to query parameters are required", http.StatusBadRequest)
		return
	}

	dateFrom, err := time.Parse("2006-01-02", fromParam)
	if err != nil {
		http.Error(w, "Invalid from date format. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	dateTo, err := time.Parse("2006-01-02", toParam)
	if err != nil {
		http.Error(w, "Invalid to date format. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	if dateFrom.After(dateTo) {
		http.Error(w, "from date cannot be after to date", http.StatusBadRequest)
		return
	}

	vitals, err := h.Repo.GetDailyVitals(r.Context(), userID, dateFrom, dateTo)
	if err != nil {
		log.Printf("Failed to get vitals history for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve vitals history", http.StatusInternalServerError)
		return
	}

	writeVitalsJSON(w, http.StatusOK, vitals)
}

func (h *Handler) GetVitalsTrends(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	period := r.URL.Query().Get("period")
	if period != "week" && period != "month" {
		http.Error(w, "Invalid period. Supported values: week, month", http.StatusBadRequest)
		return
	}

	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("Failed to load vitals timezone: %v", err)
		http.Error(w, "Failed to determine vitals date", http.StatusInternalServerError)
		return
	}

	today := time.Now().In(location)
	dateTo := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)

	var dateFrom, previousFrom, previousTo time.Time
	switch period {
	case "week":
		daysSinceMonday := (int(dateTo.Weekday()) + 6) % 7
		dateFrom = dateTo.AddDate(0, 0, -daysSinceMonday)
		previousTo = dateFrom.AddDate(0, 0, -1)
		previousFrom = previousTo.AddDate(0, 0, -6)
	case "month":
		dateFrom = dateTo.AddDate(0, 0, -29)
		previousTo = dateFrom.AddDate(0, 0, -1)
		previousFrom = previousTo.AddDate(0, 0, -29)
	}

	currentVitals, err := h.Repo.GetDailyVitals(r.Context(), userID, dateFrom, dateTo)
	if err != nil {
		log.Printf("Failed to get current vitals trends for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve vitals trends", http.StatusInternalServerError)
		return
	}

	previousVitals, err := h.Repo.GetDailyVitals(r.Context(), userID, previousFrom, previousTo)
	if err != nil {
		log.Printf("Failed to get previous vitals trends for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve vitals trends", http.StatusInternalServerError)
		return
	}

	currentMetrics := calculateVitalsTrendMetrics(currentVitals)
	previousMetrics := calculateVitalsTrendMetrics(previousVitals)
	response := VitalsTrendsResponse{
		Period:     period,
		From:       dateFrom.Format("2006-01-02"),
		To:         dateTo.Format("2006-01-02"),
		Current:    currentMetrics,
		Previous:   previousMetrics,
		Comparison: calculateVitalsTrendComparison(currentMetrics, previousMetrics),
	}

	writeVitalsJSON(w, http.StatusOK, response)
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

func writeVitalsJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Failed to encode vitals response: %v", err)
	}
}
