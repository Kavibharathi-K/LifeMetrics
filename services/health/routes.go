package health

import (
	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{Repo: repo}
}

func RegisterRoutes(r chi.Router, db *pgxpool.Pool) {
	log.Printf("component=routes event=register_routes service=health")

	repo := NewRepository(db)
	handler := NewHandler(repo)

	r.Route("/health/google", func(r chi.Router) {

		r.With(auth.AuthMiddleware).Get("/connect", handler.GoogleConnectHandler)
		r.Get("/callback", handler.GoogleCallbackHandler)
		r.With(auth.AuthMiddleware).Get("/test-token", handler.TestTokenHandler)
		r.With(auth.AuthMiddleware).Post("/sync-daily-activity", handler.SyncDailyActivity)
		r.With(auth.AuthMiddleware).Post("/sync-daily-vitals", handler.SyncDailyVitalsHandler)
		r.With(auth.AuthMiddleware).Post("/sync-sleep", handler.SyncSleepHandler)
		r.With(auth.AuthMiddleware).Get("/connection", handler.GoogleConnectionStatusHandler)
		r.With(auth.AuthMiddleware).Get("/auto-sync", handler.AutoSyncSettingsHandler)
		r.With(auth.AuthMiddleware).Put("/auto-sync", handler.AutoSyncSettingsHandler)
		r.With(auth.AuthMiddleware).Get("/get-daily-activity", handler.GetDailyActivity)
		r.With(auth.AuthMiddleware).Get("/get-activity-history", handler.GetActivityHistory)
		r.With(auth.AuthMiddleware).Get("/get-activity-trends", handler.GetActivityTrends)
		r.With(auth.AuthMiddleware).Get("/get-daily-vitals", handler.GetDailyVitals)
		r.With(auth.AuthMiddleware).Get("/get-vitals-history", handler.GetVitalsHistory)
		r.With(auth.AuthMiddleware).Get("/get-vitals-trends", handler.GetVitalsTrends)
		r.With(auth.AuthMiddleware).Get("/get-daily-sleep", handler.GetDailySleep)
		r.With(auth.AuthMiddleware).Get("/get-sleep-history", handler.GetSleepHistory)
		r.With(auth.AuthMiddleware).Get("/get-sleep-trends", handler.GetSleepTrends)
	})
}
