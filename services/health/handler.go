package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

func (h *Handler) GoogleConnectHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {

		http.Error(w, "authenticated user not found", http.StatusUnauthorized)
		return
	}
	config := GoogleOAuthConfig()

	// Generate a random state value.
	// This will later be stored against the logged-in user/session
	// and validated in the callback.
	state := uuid.New().String()

	expiresAt := time.Now().Add(10 * time.Minute)

	err = h.Repo.CreateOAuthState(r.Context(), state, userID, expiresAt)

	if err != nil {
		http.Error(w, "failed to create OAuth state", http.StatusInternalServerError)
		return
	}

	authURL := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))

	if r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{
			"authorization_url": authURL,
		}); err != nil {
			log.Printf("Failed to encode Google Health authorization URL: %v", err)
		}
		return
	}

	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func (h *Handler) GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	// Check whether Google returned an OAuth error.
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		http.Error(w, "Google OAuth error: "+errParam, http.StatusBadRequest)
		return
	}

	// Get the state returned by Google.
	state := r.URL.Query().Get("state")

	if state == "" {
		http.Error(w, "Missing OAuth state", http.StatusBadRequest)
		return
	}

	// Look up the state and get the LifeMetrics user
	// who started the OAuth flow.
	userID, expiresAt, err := h.Repo.GetOAuthState(r.Context(), state)

	if err != nil {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	// Make sure the OAuth state has not expired.
	if time.Now().After(expiresAt) {
		_ = h.Repo.DeleteOAuthState(r.Context(), state)

		http.Error(w, "OAuth state expired", http.StatusBadRequest)
		return
	}

	// Get the authorization code returned by Google.
	code := r.URL.Query().Get("code")

	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}

	config := GoogleOAuthConfig()

	// Exchange the temporary authorization code
	// for an access token and refresh token.
	token, err := config.Exchange(r.Context(), code)

	if err != nil {
		http.Error(w, "Failed to exchange authorization code: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// The OAuth state has successfully completed its purpose.
	// Delete it so it cannot be reused.
	err = h.Repo.DeleteOAuthState(r.Context(), state)

	if err != nil {
		http.Error(w, "Failed to consume OAuth state", http.StatusInternalServerError)
		return
	}

	// Store the Google OAuth tokens for this LifeMetrics user.
	err = h.Repo.UpsertHealthConnection(r.Context(), userID, "google_health", "", token.AccessToken, token.RefreshToken, token.Expiry)

	if err != nil {
		http.Error(w, "Failed to store Google Health connection", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/health?google_health=connected", http.StatusSeeOther)
}

func (h *Handler) TestTokenHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "authenticated user not found", http.StatusUnauthorized)
		return
	}

	_, err = h.GetValidAccessToken(r.Context(), userID)

	if err != nil {
		http.Error(w, "failed to get valid access token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "Google Health token is valid")
}

func (h *Handler) SyncDailyActivity(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := auth.GetUserID(ctx)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Synchronize daily activity data from Google Health.
	if err := h.SyncDailyActivityData(ctx, userID); err != nil {
		writeHealthSyncError(w, "Failed to sync daily activity", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte(`{"message":"Daily activity synchronized successfully"}`))
}

func (h *Handler) SyncDailyVitalsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err = h.SyncDailyVitalsData(r.Context(), userID)
	if err != nil {
		writeHealthSyncError(w, "Failed to sync daily vitals", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"message":"Daily vitals response fetched successfully"}`))
}

func (h *Handler) SyncSleepHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.SyncSleepData(r.Context(), userID); err != nil {
		log.Printf("Google Health sleep sync failed: %v", err)
		writeHealthSyncError(w, "Failed to fetch sleep data", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte(`{"message":"Sleep data fetched successfully"}`))
}

func (h *Handler) GoogleConnectionStatusHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	connection, err := h.Repo.GetHealthConnection(r.Context(), userID, "google_health")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"connected":false,"provider":"google_health"}`))
			return
		}

		log.Printf("Failed to get Google Health connection: %v", err)
		http.Error(w, "Failed to get connection status", http.StatusInternalServerError)
		return
	}

	_, err = h.getValidAccessTokenForConnection(r.Context(), userID, connection)
	if err != nil {
		var reauthorizationError *GoogleReauthorizationRequiredError
		if errors.As(err, &reauthorizationError) {
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"connected":                false,
				"provider":                 "google_health",
				"reauthorization_required": true,
				"error":                    reauthorizationError.Error(),
			})
			return
		}

		log.Printf("Failed to validate Google Health credentials: %v", err)
		http.Error(w, "Failed to validate Google Health connection", http.StatusServiceUnavailable)
		return
	}

	response := map[string]interface{}{
		"connected":        true,
		"provider":         "google_health",
		"provider_user_id": connection.ProviderUserID,
		"expires_at":       connection.ExpiresAt,
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) AutoSyncSettingsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		settings, err := h.Repo.GetAutoSyncSettings(r.Context(), userID)
		if err != nil {
			log.Printf("Failed to get health auto-sync settings for user %d: %v", userID, err)
			http.Error(w, "Failed to get health auto-sync settings", http.StatusInternalServerError)
			return
		}

		_, err = h.Repo.GetHealthConnection(r.Context(), userID, "google_health")
		if err == nil {
			settings.Connected = true
		} else if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("Failed to check health connection for user %d: %v", userID, err)
			http.Error(w, "Failed to check health connection", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, settings)

	case http.MethodPut:
		var request struct {
			Enabled *bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Enabled == nil {
			http.Error(w, "A boolean enabled value is required", http.StatusBadRequest)
			return
		}

		var connected, reauthorizationRequired bool
		if *request.Enabled {
			var connectionErr error
			connected, reauthorizationRequired, connectionErr =
				h.checkGoogleHealthConnection(r.Context(), userID)
			if connectionErr != nil {
				log.Printf("Failed to check health connection for user %d: %v", userID, connectionErr)
				http.Error(w, "Failed to check health connection", http.StatusServiceUnavailable)
				return
			}
			if !connected {
				if reauthorizationRequired {
					http.Error(w, "Reconnect Google Health before enabling automatic sync", http.StatusConflict)
				} else {
					http.Error(w, "Connect Google Health before enabling automatic sync", http.StatusConflict)
				}
				return
			}
		} else {
			_, connectionErr := h.Repo.GetHealthConnection(r.Context(), userID, "google_health")
			if connectionErr == nil {
				connected = true
			} else if !errors.Is(connectionErr, pgx.ErrNoRows) {
				log.Printf("Failed to check health connection for user %d: %v", userID, connectionErr)
				http.Error(w, "Failed to check health connection", http.StatusInternalServerError)
				return
			}
		}

		settings, err := h.Repo.SetAutoSyncEnabled(r.Context(), userID, *request.Enabled)
		if err != nil {
			log.Printf("Failed to update health auto-sync settings for user %d: %v", userID, err)
			http.Error(w, "Failed to update health auto-sync settings", http.StatusInternalServerError)
			return
		}
		settings.Connected = connected
		settings.ReauthorizationRequired = reauthorizationRequired
		writeJSON(w, http.StatusOK, settings)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) checkGoogleHealthConnection(ctx context.Context, userID int64) (bool, bool, error) {
	connection, err := h.Repo.GetHealthConnection(ctx, userID, "google_health")
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}

	if _, err := h.getValidAccessTokenForConnection(ctx, userID, connection); err != nil {
		var reauthorizationError *GoogleReauthorizationRequiredError
		if errors.As(err, &reauthorizationError) {
			return false, true, nil
		}
		return false, false, err
	}

	return true, false, nil
}

func writeHealthSyncError(w http.ResponseWriter, fallback string, err error) {
	var reauthorizationError *GoogleReauthorizationRequiredError
	if errors.As(err, &reauthorizationError) {
		log.Printf("Google Health requires reauthorization: %v", err)
		writeJSON(w, http.StatusConflict, map[string]interface{}{
			"error":                    reauthorizationError.Error(),
			"reauthorization_required": true,
		})
		return
	}

	http.Error(w, fmt.Sprintf("%s: %v", fallback, err), http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (h *Handler) GetDailyActivity(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := auth.GetUserID(ctx)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	dateParam := r.URL.Query().Get("date")
	if dateParam == "" {
		http.Error(w, "date query parameter is required", http.StatusBadRequest)
		return
	}

	activityDate, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		http.Error(w, "Invalid date format. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	activities, err := h.Repo.GetDailyActivity(ctx, userID, activityDate, activityDate)
	if err != nil {
		log.Printf("Failed to get daily activity for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve daily activity", http.StatusInternalServerError)
		return
	}

	if len(activities) == 0 {
		http.Error(w, "No activity data found for the requested date", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(activities[0]); err != nil {
		log.Printf("Failed to encode daily activity response: %v", err)
	}
}

func (h *Handler) GetActivityHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := auth.GetUserID(ctx)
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

	activities, err := h.Repo.GetDailyActivity(ctx, userID, dateFrom, dateTo)
	if err != nil {
		log.Printf("Failed to get activity history for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve activity history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(activities); err != nil {
		log.Printf("Failed to encode activity history response: %v", err)
	}
}

func (h *Handler) GetActivityTrends(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := auth.GetUserID(ctx)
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
		log.Printf("Failed to load activity timezone: %v", err)
		http.Error(w, "Failed to determine activity date", http.StatusInternalServerError)
		return
	}

	today := time.Now().In(location)

	dateTo := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)

	var dateFrom, previousFrom, previousTo time.Time

	switch period {
	case "week":
		// Calculate the Monday of the current week.
		daysSinceMonday := (int(dateTo.Weekday()) + 6) % 7
		dateFrom = dateTo.AddDate(0, 0, -daysSinceMonday)

		// Previous week: Monday to Sunday.
		previousTo = dateFrom.AddDate(0, 0, -1)
		previousFrom = previousTo.AddDate(0, 0, -6)

	case "month":
		// Current rolling 30-day period.
		dateFrom = dateTo.AddDate(0, 0, -29)

		// Previous rolling 30-day period.
		previousTo = dateFrom.AddDate(0, 0, -1)
		previousFrom = previousTo.AddDate(0, 0, -29)
	}

	currentActivities, err := h.Repo.GetDailyActivity(ctx, userID, dateFrom, dateTo)
	if err != nil {
		log.Printf("Failed to get current activity trends for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve activity trends", http.StatusInternalServerError)
		return
	}

	previousActivities, err := h.Repo.GetDailyActivity(ctx, userID, previousFrom, previousTo)
	if err != nil {
		log.Printf("Failed to get previous activity trends for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve activity trends", http.StatusInternalServerError)
		return
	}

	currentMetrics := calculateActivityTrendMetrics(currentActivities)
	previousMetrics := calculateActivityTrendMetrics(previousActivities)

	response := ActivityTrendsResponse{
		Period:     period,
		From:       dateFrom.Format("2006-01-02"),
		To:         dateTo.Format("2006-01-02"),
		Current:    currentMetrics,
		Previous:   previousMetrics,
		Comparison: calculateActivityTrendComparison(currentMetrics, previousMetrics),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode activity trends response: %v", err)
	}
}

func (h *Handler) GetDailySleep(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get requested date.
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		http.Error(w, "date parameter is required (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("Failed to load timezone: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	sleepDate, err := time.ParseInLocation("2006-01-02", dateStr, loc)
	if err != nil {
		http.Error(w, "Invalid date format. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	// Get authenticated user ID.
	userID, err := auth.GetUserID(ctx)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Retrieve daily sleep data.
	sessions, err := h.Repo.GetDailySleep(ctx, userID, sleepDate)
	if err != nil {
		log.Printf("Failed to retrieve daily sleep for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve sleep data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		log.Printf("Failed to encode daily sleep response: %v", err)
	}
}

func (h *Handler) GetSleepHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr == "" || toStr == "" {
		http.Error(w, "from and to parameters are required (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("Failed to load timezone: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	fromDate, err := time.ParseInLocation("2006-01-02", fromStr, loc)
	if err != nil {
		http.Error(w, "Invalid from date. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	toDate, err := time.ParseInLocation("2006-01-02", toStr, loc)
	if err != nil {
		http.Error(w, "Invalid to date. Expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	if fromDate.After(toDate) {
		http.Error(w, "from date cannot be after to date", http.StatusBadRequest)
		return
	}

	userID, err := auth.GetUserID(ctx)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	sessions, err := h.Repo.GetSleepHistory(ctx, userID, fromDate, toDate)
	if err != nil {
		log.Printf("Failed to retrieve sleep history for user %d: %v", userID, err)
		http.Error(w, "Failed to retrieve sleep history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		log.Printf("Failed to encode sleep history response: %v", err)
	}
}

func (h *Handler) GetSleepTrends(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	period := r.URL.Query().Get("period")
	if period == "" {
		period = "week"
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		http.Error(w, "Failed to load timezone", http.StatusInternalServerError)
		return
	}

	today := time.Now().In(loc)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)

	var fromDate, toDate time.Time
	var previousFromDate, previousToDate time.Time

	switch period {
	case "week":
		// Current week: Monday to today.
		daysSinceMonday := (int(today.Weekday()) + 6) % 7
		fromDate = today.AddDate(0, 0, -daysSinceMonday)
		toDate = today

		// Previous week: Monday to Sunday.
		previousToDate = fromDate.AddDate(0, 0, -1)
		previousFromDate = previousToDate.AddDate(0, 0, -6)

	case "month":
		// Current period: rolling 30 days ending today.
		fromDate = today.AddDate(0, 0, -29)
		toDate = today

		// Previous period: preceding 30 days.
		previousToDate = fromDate.AddDate(0, 0, -1)
		previousFromDate = previousToDate.AddDate(0, 0, -29)

	default:
		http.Error(w, "Invalid period. Use week or month", http.StatusBadRequest)
		return
	}

	userID, err := auth.GetUserID(ctx)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Fetch current-period sleep sessions.
	currentSessions, err := h.Repo.GetSleepSessionsByDateRange(ctx, userID, fromDate, toDate)
	if err != nil {
		log.Printf("Failed to fetch current sleep trends: %v", err)
		http.Error(w, "Failed to fetch sleep trends", http.StatusInternalServerError)
		return
	}

	// Fetch previous-period sleep sessions.
	previousSessions, err := h.Repo.GetSleepSessionsByDateRange(ctx, userID, previousFromDate, previousToDate)
	if err != nil {
		log.Printf("Failed to fetch previous sleep trends: %v", err)
		http.Error(w, "Failed to fetch previous sleep trends", http.StatusInternalServerError)
		return
	}

	// Calculate current vs previous period metrics.
	result, err := CalculateSleepTrends(currentSessions, previousSessions, period, fromDate, toDate)
	if err != nil {
		log.Printf("Failed to calculate sleep trends: %v", err)
		http.Error(w, "Failed to calculate sleep trends", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("Failed to encode sleep trends response: %v", err)
	}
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

func writeVitalsJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Failed to encode vitals response: %v", err)
	}
}
