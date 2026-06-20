package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/rakshityadav1868/Job-Extractor/internal/services"
)

type Scheduler struct {
	syncService *services.SyncService
	interval    time.Duration
}

// NewScheduler creates a scheduler that ticks periodically to run the sync service
func NewScheduler(syncService *services.SyncService, interval time.Duration) *Scheduler {
	return &Scheduler{
		syncService: syncService,
		interval:    interval,
	}
}

// Start launches the scheduler ticker loop. It blocks, so it should be run in a goroutine.
func (s *Scheduler) Start(ctx context.Context) {
	slog.Info("starting scheduler ticker loop", slog.Duration("interval", s.interval))

	// Trigger initial sync immediately on start
	slog.Info("scheduler: running initial startup sync")
	if err := s.syncService.RunSync(ctx); err != nil {
		slog.Error("scheduler: initial startup sync failed", slog.Any("error", err))
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("scheduler ticker loop stopped")
			return
		case <-ticker.C:
			slog.Info("scheduler: triggering periodic sync")
			if err := s.syncService.RunSync(ctx); err != nil {
				slog.Error("scheduler: periodic sync failed", slog.Any("error", err))
			}
		}
	}
}
