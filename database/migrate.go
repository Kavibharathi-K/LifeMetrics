package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RunMigrations(pool *pgxpool.Pool) error {

	ctx := context.Background()

	log.Println("Running TABLE migrations...")
	log.Printf("component=migrations event=table_migrations_started")
	//Table migrations
	err := runFolderMigrations(ctx, pool, "migrations/tables")
	if err != nil {
		log.Printf("component=migrations event=table_migrations_failed error=%q", err)
		return err
	}

	log.Println("Running PROC migrations...")
	log.Printf("component=migrations event=procedure_migrations_started")
	//Proc migrations
	err = runFolderMigrations(ctx, pool, "migrations/procs")
	if err != nil {
		log.Printf("component=migrations event=procedure_migrations_failed error=%q", err)
		return err
	}

	log.Println("All migrations completed ✅")
	log.Printf("component=migrations event=all_migrations_completed")

	return nil
}

func runFolderMigrations(ctx context.Context, pool *pgxpool.Pool, folder string) error {

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT NOW()
		)
	`); err != nil {
		log.Printf("component=migrations event=schema_migrations_bootstrap_failed folder=%s error=%q", folder, err)
		return err
	}

	files, err := filepath.Glob(filepath.Join(folder, "*.sql"))
	if err != nil {
		log.Printf("component=migrations event=file_glob_failed folder=%s error=%q", folder, err)
		return err
	}
	log.Printf("component=migrations event=folder_discovered folder=%s migrations=%d", folder, len(files))

	sort.Strings(files)

	for _, file := range files {

		version := filepath.Base(file)

		var exists bool

		err := pool.QueryRow(ctx, `SELECT EXISTS (
				SELECT 1
				FROM schema_migrations
				WHERE version=$1
			)`, version).Scan(&exists)

		if err != nil {
			log.Printf("component=migrations event=version_check_failed migration=%s error=%q", version, err)
			return err
		}

		if exists {
			log.Printf("component=migrations event=migration_already_applied migration=%s", version)
			continue
		}

		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			log.Printf("component=migrations event=file_read_failed migration=%s error=%q", version, err)
			return err
		}

		log.Println("Applying:", version)
		log.Printf("component=migrations event=migration_applying migration=%s", version)

		_, err = pool.Exec(ctx, string(sqlBytes))
		if err != nil {
			log.Printf("component=migrations event=migration_failed migration=%s error=%q", version, err)
			return err
		}

		_, err = pool.Exec(ctx, `INSERT INTO schema_migrations (version)
			 VALUES ($1)`, version)
		if err != nil {
			log.Printf("component=migrations event=version_record_failed migration=%s error=%q", version, err)
			return err
		}

		fmt.Println("✅ Applied migration:", version)
		log.Printf("component=migrations event=migration_applied migration=%s", version)
	}

	return nil
}
