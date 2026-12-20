package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Kavibharathi-K/lifemetrics/database"
	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/Kavibharathi-K/lifemetrics/services/food"
	"github.com/Kavibharathi-K/lifemetrics/services/health"
	"github.com/Kavibharathi-K/lifemetrics/services/logging"
	"github.com/Kavibharathi-K/lifemetrics/services/meal"
	"github.com/Kavibharathi-K/lifemetrics/services/meal_item"
	"github.com/Kavibharathi-K/lifemetrics/services/usda"
	"github.com/Kavibharathi-K/lifemetrics/services/user_metrics"
	"github.com/Kavibharathi-K/lifemetrics/services/workout"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	logging.Configure()
	log.Println("component=server event=startup_started")
	if err := database.LoadDotEnv(".env"); err != nil {
		log.Printf("component=server event=env_load_failed error=%q", err)
		log.Fatal("server startup aborted")
	}

	db, err := database.NewPostgresConnection()
	if err != nil {
		log.Printf("component=database event=connection_failed error=%q", err)
		log.Fatal("server startup aborted")
	}
	log.Println("component=database event=connection_ready")

	err = database.RunMigrations(db)
	if err != nil {
		log.Printf("component=migrations event=startup_failed error=%q", err)
		log.Fatal("server startup aborted")
	}

	r := chi.NewRouter()
	r.Use(logging.RequestMiddleware)
	r.Use(middleware.Recoverer)

	food.RegisterRoutes(r, db)
	meal_item.RegisterRoutes(r, db)
	meal.RegisterRoutes(r, db)
	user_metrics.RegisterRoutes(r, db)
	usda.RegisterRoutes(r)
	workout.RegisterRoutes(r, db)
	health.RegisterRoutes(r, db)
	auth.RegisterRoutes(r, db)
	workoutRepo := workout.NewRepository(db)
	workoutService := workout.NewWorkoutService(workoutRepo, workout.NewEmailService())
	workout.StartWorkoutScheduler(workoutService)
	log.Printf("component=workout_scheduler event=scheduler_started")
	healthHandler := health.NewHandler(health.NewRepository(db))
	if err := health.StartAutoSyncScheduler(healthHandler); err != nil {
		log.Printf("component=health_auto_sync event=scheduler_start_failed error=%q", err)
		log.Fatal("server startup aborted")
	}

	log.Println("=======================")
	log.Println("Life Metrics is running")
	log.Println("=======================")

	// pages
	r.Get("/", HomePage)
	r.Get("/login", LoginPage)
	r.Get("/register", RegisterPage)
	r.Get("/food", FoodPage)
	r.Get("/meals", MealsPage)
	r.Get("/goals", GoalsPage)
	r.Get("/workout", WorkoutPage)
	r.Get("/health", HealthPage)
	r.Get("/health/{section}", HealthSectionPage)

	// static files
	fs := http.FileServer(http.Dir("./assets/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))

	wd, _ := os.Getwd()
	log.Printf("component=server event=working_directory working_directory=%q", wd)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("component=server event=startup_completed port=%s", port)
	err = http.ListenAndServe("0.0.0.0:"+port, r)
	if err != nil {
		log.Printf("component=server event=http_server_failed port=%s error=%q", port, err)
		log.Fatal("server shutdown")
	}
}
