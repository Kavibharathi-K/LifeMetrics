package user_metrics

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{Repo: repo}
}

func RegisterRoutes(r chi.Router, db *pgxpool.Pool) {
	log.Printf("component=routes event=register_routes service=user_metrics")

	repo := NewRepository(db)
	handler := NewHandler(repo)

	r.Route("/usermetrics", func(r chi.Router) {

		r.Use(auth.AuthMiddleware)

		r.Post("/addusermetrics", handler.CreateUserMetrics)
		r.Get("/getlatestusermetrics", handler.GetLatestUserMetrics)

	})
}
func (h *Handler) CreateUserMetrics(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserID(r.Context())

	if err != nil {

		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return

	}
	var req UserMetrics
	err = json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.UserId = userID

	req.Gender = strings.ToLower(strings.TrimSpace(req.Gender))
	req.ActivityLevel = strings.ToLower(strings.TrimSpace(req.ActivityLevel))
	if req.Age < 1 || req.HeightCm <= 0 || req.WeightKg <= 0 {
		http.Error(w, "age, height_cm, and weight_kg must be greater than zero", http.StatusBadRequest)
		return
	}
	if req.Gender != "male" && req.Gender != "female" {
		http.Error(w, "gender must be male or female", http.StatusBadRequest)
		return
	}
	if _, ok := activityMultiplier[req.ActivityLevel]; !ok {
		http.Error(w, "invalid activity_level", http.StatusBadRequest)
		return
	}
	if req.FiberGoal == 0 {
		req.FiberGoal = 35
	} else if req.FiberGoal < 0 {
		http.Error(w, "fiber_goal must be greater than zero", http.StatusBadRequest)
		return
	}

	calories := CalculateMaintenanceCalories(req.Age, req.Gender, req.HeightCm, req.WeightKg, req.ActivityLevel)
	req.MaintenanceCalories = calories

	proteinGoal, carbGoal, fatGoal := CalculateMacroGoals(calories, int(req.WeightKg))

	req.MaintenanceCalories = calories

	req.ProteinGoal = proteinGoal
	req.CarbGoal = carbGoal
	req.FatGoal = fatGoal
	_, err = h.Repo.CreateUserMetrics(r.Context(), req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"maintenance_calories": calories,
		"protein_goal":         proteinGoal,
		"carb_goal":            carbGoal,
		"fat_goal":             fatGoal,
		"fiber_goal":           req.FiberGoal,
	})
}

func (h *Handler) GetLatestUserMetrics(

	w http.ResponseWriter,
	r *http.Request,

) {
	userID, err := auth.GetUserID(r.Context())
	if err != nil {

		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	data, err :=
		h.Repo.GetLatestUserMetrics(r.Context(), userID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).
		Encode(data)
}
