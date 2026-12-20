package user_metrics

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateUserMetrics(
	ctx context.Context,
	m UserMetrics,
) (int, error) {

	query := `
		SELECT user_metrics_add(
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11
		)
	`

	var id int

	err := r.DB.QueryRow(ctx, query, m.UserId, m.Age, m.Gender, m.HeightCm, m.WeightKg, m.ActivityLevel, m.MaintenanceCalories, m.ProteinGoal, m.CarbGoal, m.FatGoal, m.FiberGoal).Scan(&id)
	if err != nil {
		log.Printf("component=user_metrics_db event=create_failed user_id=%d error=%q", m.UserId, err)
	} else {
		log.Printf("component=user_metrics_db event=create_succeeded user_id=%d metrics_id=%d", m.UserId, id)
	}

	return id, err
}

func (r *Repository) GetLatestUserMetrics(
	ctx context.Context,
	userID int64,
) (UserMetrics, error) {

	var m UserMetrics

	query := `
		SELECT *
		FROM usermetrics_getlatest($1)
	`

	err := r.DB.QueryRow(ctx, query, userID).Scan(&m.Id, &m.UserId, &m.Age, &m.Gender, &m.HeightCm, &m.WeightKg, &m.ActivityLevel, &m.MaintenanceCalories, &m.ProteinGoal, &m.CarbGoal, &m.FatGoal, &m.FiberGoal, &m.CreatedAt)
	if err != nil {
		log.Printf("component=user_metrics_db event=get_latest_failed user_id=%d error=%q", userID, err)
	} else {
		log.Printf("component=user_metrics_db event=get_latest_succeeded user_id=%d metrics_id=%d", userID, m.Id)
	}

	return m, err
}
