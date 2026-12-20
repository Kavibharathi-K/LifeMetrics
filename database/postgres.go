package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

func LoadDotEnv(path string) error {
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read local environment file: %w", err)
	}

	for lineNumber, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			return fmt.Errorf("invalid local environment entry on line %d", lineNumber+1)
		}

		if len(value) >= 2 &&
			((value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}

		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("set local environment %s: %w", key, err)
			}
		}
	}

	return nil
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

func NewPostgresConnection() (*pgxpool.Pool, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		host := strings.TrimSpace(os.Getenv("PGHOST"))
		port := strings.TrimSpace(os.Getenv("PGPORT"))
		database := strings.TrimSpace(os.Getenv("PGDATABASE"))
		user := strings.TrimSpace(os.Getenv("PGUSER"))
		password := strings.TrimSpace(os.Getenv("PGPASSWORD"))
		sslMode := strings.TrimSpace(os.Getenv("PGSSLMODE"))

		if host != "" && port != "" && database != "" && user != "" {
			dsn = fmt.Sprintf(
				"postgres://%s:%s@%s:%s/%s",
				user,
				password,
				host,
				port,
				database,
			)
			if sslMode != "" {
				dsn += "?sslmode=" + sslMode
			}
		} else {
			return nil, fmt.Errorf(
				"DATABASE_URL or PGHOST/PGPORT/PGDATABASE/PGUSER is required",
			)
		}
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Printf("component=database event=pool_create_failed error=%q", err)
		return nil, err
	}

	err = pool.Ping(context.Background())
	if err != nil {
		pool.Close()
		log.Printf("component=database event=ping_failed error=%q", err)
		return nil, err
	}

	log.Println("Database connection established successfully ✅")

	return pool, nil
}
