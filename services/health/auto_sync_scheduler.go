package health

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

func StartAutoSyncScheduler(handler *Handler) error {
	scheduler := cron.New()
	var runMu sync.Mutex
	if _, err := scheduler.AddFunc("@every 1m", func() {
		if !runMu.TryLock() {
			return
		}
		defer runMu.Unlock()
		runDueAutoSyncs(handler)
	}); err != nil {
		return fmt.Errorf("schedule health auto-sync: %w", err)
	}

	scheduler.Start()
	log.Println("Health auto-sync scheduler started")
	return nil
}

func runDueAutoSyncs(handler *Handler) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()

	userIDs, err := handler.Repo.ClaimDueAutoSyncUsers(ctx)
	if err != nil {
		log.Printf("Failed to claim due health auto-sync users: %v", err)
		return
	}
	if len(userIDs) == 0 {
		return
	}

	semaphore := make(chan struct{}, autoSyncBatchSize)
	var workers sync.WaitGroup

	for _, userID := range userIDs {
		select {
		case semaphore <- struct{}{}:
		case <-ctx.Done():
			log.Printf("Health auto-sync batch stopped before all users were started: %v", ctx.Err())
			workers.Wait()
			return
		}

		workers.Add(1)
		go func(userID int64) {
			defer workers.Done()
			defer func() { <-semaphore }()
			syncUserHealthData(ctx, handler, userID)
		}(userID)
	}

	workers.Wait()
}

func syncUserHealthData(ctx context.Context, handler *Handler, userID int64) {
	syncs := []struct {
		name string
		run  func(context.Context, int64) error
	}{
		{name: "activity", run: handler.SyncDailyActivityData},
		{name: "vitals", run: handler.SyncDailyVitalsData},
		{name: "sleep", run: handler.SyncSleepData},
	}

	var syncErrors []error
	for _, syncTask := range syncs {
		if err := syncTask.run(ctx, userID); err != nil {
			log.Printf("Automatic Google Health %s sync failed for user %d: %v", syncTask.name, userID, err)
			syncErrors = append(syncErrors, fmt.Errorf("%s: %w", syncTask.name, err))
		}
	}

	if err := handler.Repo.CompleteAutoSync(ctx, userID, len(syncErrors) == 0); err != nil {
		log.Printf("Failed to record automatic health sync for user %d: %v", userID, err)
	}
	if len(syncErrors) > 0 {
		log.Printf("Automatic Google Health sync incomplete for user %d: %v", userID, errors.Join(syncErrors...))
	}
}
