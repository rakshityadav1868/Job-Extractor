package services

import (
	"context"
	"log/slog"

	"github.com/rakshityadav1868/Job-Extractor/internal/config"
	"github.com/rakshityadav1868/Job-Extractor/internal/fetcher"
	"github.com/rakshityadav1868/Job-Extractor/internal/repository"
	"github.com/rakshityadav1868/Job-Extractor/internal/sheets"
)

type SyncService struct {
	repo    repository.Repository
	fetcher fetcher.Source
	config  *config.Config
}

// NewSyncService creates a new orchestrator for syncing jobs
func NewSyncService(repo repository.Repository, f fetcher.Source, cfg *config.Config) *SyncService {
	return &SyncService{
		repo:    repo,
		fetcher: f,
		config:  cfg,
	}
}

// RunSync executes the complete sync pipeline: Fetch -> DB Upsert -> Mark Stale -> Sheet Sync
func (s *SyncService) RunSync(ctx context.Context) error {
	slog.Info("starting job sync process")

	// 1. Fetch & Parse Jobs
	jobs, err := s.fetcher.Fetch(ctx)
	if err != nil {
		slog.Error("failed to fetch jobs from source", slog.String("source", s.fetcher.Name()), slog.Any("error", err))
		return err
	}

	// 2. Upsert into database
	insertedCount := 0
	updatedCount := 0
	for _, j := range jobs {
		inserted, updated, err := s.repo.Upsert(ctx, &j)
		if err != nil {
			// Log individual job failure but continue processing other jobs as required
			slog.Warn("failed to upsert job", slog.String("company", j.Company), slog.String("title", j.Title), slog.Any("error", err))
			continue
		}
		if inserted {
			insertedCount++
		} else if updated {
			updatedCount++
		}
	}

	slog.Info("database upsert completed",
		slog.Int("total_fetched", len(jobs)),
		slog.Int("inserted", insertedCount),
		slog.Int("updated", updatedCount),
	)

	// 3. Mark stale jobs inactive (not seen in last 48 hours)
	staleCount, err := s.repo.MarkStaleJobsInactive(ctx, 48)
	if err != nil {
		slog.Error("failed to mark stale jobs inactive", slog.Any("error", err))
	} else if staleCount > 0 {
		slog.Info("marked stale jobs inactive", slog.Int("count", staleCount))
	}

	// 4. Sync Google Sheets (optional check)
	if s.config.GoogleSheetID == "" || s.config.GoogleCredentialsPath == "" {
		slog.Info("skipping Google Sheets sync (GOOGLE_SHEET_ID or GOOGLE_CREDENTIALS_PATH not set)")
		return nil
	}

	slog.Info("initializing Google Sheets sync")
	sheetsClient, err := sheets.NewClient(s.config.GoogleCredentialsPath, s.config.GoogleSheetID)
	if err != nil {
		slog.Error("failed to initialize Google Sheets client", slog.Any("error", err))
		return nil // Continue and do not fail sync process
	}

	// Fetch all jobs to sync complete list (including active/inactive statuses)
	allJobs, err := s.repo.ListAll(ctx)
	if err != nil {
		slog.Error("failed to list all jobs from repository for sheet sync", slog.Any("error", err))
		return nil
	}

	err = sheetsClient.SyncJobs(ctx, allJobs)
	if err != nil {
		slog.Error("failed to sync jobs to Google Sheets", slog.Any("error", err))
	}

	return nil
}
