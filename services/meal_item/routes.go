package meal_item

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/Kavibharathi-K/lifemetrics/services/timezone"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{Repo: repo}
}

func RegisterRoutes(r chi.Router, db *pgxpool.Pool) {
	log.Printf("component=routes event=register_routes service=meal_item")

	repo := NewRepository(db)
	handler := NewHandler(repo)
	r.Route("/mealitems", func(r chi.Router) {
		r.Use(auth.AuthMiddleware)
		r.Post("/addmealitem", handler.AddMealItem)
		r.Get("/getMealItem", handler.GetMealItem)
	})

}

func (h *Handler) AddMealItem(w http.ResponseWriter, r *http.Request) {

	var request struct {
		MealType        string  `json:"meal_type"`
		FoodName        string  `json:"food_name"`
		Quantity        float64 `json:"quantity"`
		MeasurementType string  `json:"measurement_type"`
		TimeZone        string  `json:"time_zone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid meal item request", http.StatusBadRequest)
		return
	}

	userID, err := auth.GetUserID(r.Context())
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	request.MealType = strings.ToLower(strings.TrimSpace(request.MealType))
	if request.MealType == "snacks" {
		request.MealType = "snack"
	}
	switch request.MealType {
	case "breakfast", "lunch", "dinner", "snack":
	default:
		http.Error(w, "invalid meal_type", http.StatusBadRequest)
		return
	}

	request.FoodName = strings.TrimSpace(request.FoodName)
	if request.FoodName == "" {
		http.Error(w, "food_name is required", http.StatusBadRequest)
		return
	}
	if request.Quantity <= 0 || math.IsNaN(request.Quantity) || math.IsInf(request.Quantity, 0) {
		http.Error(w, "quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	request.MeasurementType = strings.ToLower(strings.TrimSpace(request.MeasurementType))
	if request.MeasurementType == "" {
		http.Error(w, "measurement_type is required", http.StatusBadRequest)
		return
	}

	today, err := timezone.CurrentDateInTimezone(request.TimeZone, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.Repo.AddMealItem(
		r.Context(),
		userID,
		request.MealType,
		today,
		request.FoodName,
		request.Quantity,
		request.MeasurementType,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22023" {
			http.Error(w, pgErr.Message, http.StatusBadRequest)
			return
		}
		http.Error(w, "failed to add meal item", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":          "Meal item added successfully",
		"meal_type":        request.MealType,
		"food_name":        request.FoodName,
		"quantity":         request.Quantity,
		"measurement_type": request.MeasurementType,
		"meal_date":        today,
	})
}

func (h *Handler) GetMealItem(
	w http.ResponseWriter,
	r *http.Request,
) {

	userID, err := auth.GetUserID(r.Context())

	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	items, err := h.Repo.GetMealItems(r.Context(), userID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(items)
}
