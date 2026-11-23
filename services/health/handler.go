package health

import (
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

	fmt.Printf("Starting Google Health OAuth for user_id=%d, state=%s\n", userID, state)

	authURL := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
	fmt.Println("Google OAuth URL:")
	fmt.Println(authURL)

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

	w.Header().Set("Content-Type", "text/plain")

	fmt.Fprintf(w, "Google Health connected successfully!\n")
}

func (h *Handler) TestTokenHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "authenticated user not found", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.GetValidAccessToken(r.Context(), userID)

	if err != nil {
		http.Error(w, "failed to get valid access token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "Google Health token is valid")
	fmt.Fprintln(w, "Access Token:", accessToken)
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
		http.Error(w, fmt.Sprintf("Failed to sync daily activity: %v", err), http.StatusInternalServerError)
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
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
		http.Error(w, "Failed to fetch sleep data", http.StatusInternalServerError)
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

	response := map[string]interface{}{
		"connected":        true,
		"provider":         "google_health",
		"provider_user_id": connection.ProviderUserID,
		"expires_at":       connection.ExpiresAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode connection status response: %v", err)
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

	dateTo := time.Date(
		today.Year(),
		today.Month(),
		today.Day(),
		0, 0, 0, 0,
		location,
	)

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
