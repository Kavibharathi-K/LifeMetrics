package meal

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/Kavibharathi-K/lifemetrics/services/timezone"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{Repo: repo}
}

func RegisterRoutes(r chi.Router, db *pgxpool.Pool) {
	log.Printf("component=routes event=register_routes service=meal")

	repo := NewRepository(db)
	handler := NewHandler(repo)

	r.Route("/meals", func(r chi.Router) {
		r.Use(auth.AuthMiddleware)
		r.Get("/gettodaynutrition", handler.GetTodayNutrition)
		r.Get("/getmealsbydate", handler.GetMealsByDate)
	})
}

func (h *Handler) GetTodayNutrition(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())

	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	date, err := timezone.CurrentDateInTimezone(
		r.URL.Query().Get("time_zone"),
		time.Now(),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	todayMeals, err := h.Repo.GetTodayNutrition(r.Context(), userID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// send JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todayMeals)
}

func (h *Handler) GetMealsByDate(w http.ResponseWriter, r *http.Request) {

	userID, err := auth.GetUserID(r.Context())

	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	date := r.URL.Query().Get("date")

	if date == "" {
		date, err = timezone.CurrentDateInTimezone(
			r.URL.Query().Get("time_zone"),
			time.Now(),
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else if parsedDate, parseErr := time.Parse("2006-01-02", date); parseErr != nil || parsedDate.Format("2006-01-02") != date {
		http.Error(w, "date must use YYYY-MM-DD format", http.StatusBadRequest)
		return
	}

	response, err :=
		h.Repo.GetMealsByDate(r.Context(), userID, date)

	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().
		Set("Content-Type", "application/json")

	json.NewEncoder(w).
		Encode(response)
}
