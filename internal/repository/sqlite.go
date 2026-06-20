package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
	"github.com/rakshityadav1868/Job-Extractor/internal/models"
)

// Repository interface defines operations on job storage
type Repository interface {
	Upsert(ctx context.Context, job *models.Job) (inserted bool, updated bool, err error)
	MarkStaleJobsInactive(ctx context.Context, thresholdHours int) (int, error)
	ListActive(ctx context.Context) ([]models.Job, error)
	ListAll(ctx context.Context) ([]models.Job, error)
	GetStats(ctx context.Context) (total, active, inactive, applied int, err error)
	UpdateStatus(ctx context.Context, id string, status string) error
	Close() error
}

type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository creates and initializes SQLite db connection, applying migrations
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory %s: %w", dir, err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return repo, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

// GenerateJobID computes SHA-256 fingerprint for a job to prevent duplication
func GenerateJobID(company, title, url string) string {
	normCompany := strings.ToLower(strings.TrimSpace(company))
	normTitle := strings.ToLower(strings.TrimSpace(title))
	normURL := strings.ToLower(strings.TrimSpace(url))

	hasher := sha256.New()
	hasher.Write([]byte(normCompany + normTitle + normURL))
	return hex.EncodeToString(hasher.Sum(nil))
}

func (r *SQLiteRepository) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		company TEXT,
		title TEXT,
		location TEXT,
		job_url TEXT UNIQUE,
		company_url TEXT,
		source TEXT,
		first_seen_at DATETIME,
		last_seen_at DATETIME,
		active BOOLEAN,
		applied_status TEXT,
		notes TEXT
	);`
	_, err := r.db.Exec(schema)
	return err
}

func (r *SQLiteRepository) Upsert(ctx context.Context, job *models.Job) (inserted bool, updated bool, err error) {
	if job.ID == "" {
		job.ID = GenerateJobID(job.Company, job.Title, job.JobURL)
	}

	// Check if already exists
	var existingLastSeen time.Time
	var existingActive bool
	row := r.db.QueryRowContext(ctx, "SELECT last_seen_at, active FROM jobs WHERE id = ?", job.ID)
	err = row.Scan(&existingLastSeen, &existingActive)

	now := time.Now().UTC()

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Insert new job record
			job.FirstSeenAt = now
			job.LastSeenAt = now
			job.Active = true
			if job.AppliedStatus == "" {
				job.AppliedStatus = models.StatusNotApplied
			}

			slog.Debug("inserting job", slog.String("id", job.ID), slog.String("company", job.Company), slog.String("title", job.Title))
			_, err = r.db.ExecContext(ctx, `
				INSERT INTO jobs (id, company, title, location, job_url, company_url, source, first_seen_at, last_seen_at, active, applied_status, notes)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				job.ID, job.Company, job.Title, job.Location, job.JobURL, job.CompanyURL, job.Source, job.FirstSeenAt, job.LastSeenAt, job.Active, job.AppliedStatus, job.Notes)
			if err != nil {
				return false, false, fmt.Errorf("failed to insert job: %w", err)
			}
			return true, false, nil
		}
		return false, false, fmt.Errorf("failed to check existing job: %w", err)
	}

	// Update existing record
	job.LastSeenAt = now
	job.Active = true

	slog.Debug("updating job seen time", slog.String("id", job.ID), slog.String("company", job.Company))
	_, err = r.db.ExecContext(ctx, `
		UPDATE jobs SET 
			last_seen_at = ?,
			active = ?,
			location = ?,
			company_url = ?,
			title = ?
		WHERE id = ?`,
		job.LastSeenAt, job.Active, job.Location, job.CompanyURL, job.Title, job.ID)
	if err != nil {
		return false, false, fmt.Errorf("failed to update job: %w", err)
	}
	return false, true, nil
}

func (r *SQLiteRepository) MarkStaleJobsInactive(ctx context.Context, thresholdHours int) (int, error) {
	thresholdTime := time.Now().UTC().Add(-time.Duration(thresholdHours) * time.Hour)
	slog.Info("marking stale jobs inactive", slog.Int("threshold_hours", thresholdHours), slog.Time("threshold_time", thresholdTime))

	// Find active jobs that have not been seen since thresholdTime
	res, err := r.db.ExecContext(ctx, `
		UPDATE jobs SET active = 0 
		WHERE active = 1 AND last_seen_at < ?`, thresholdTime)
	if err != nil {
		return 0, fmt.Errorf("failed to mark stale jobs inactive: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	if rowsAffected > 0 {
		slog.Info("marked stale jobs inactive", slog.Int64("count", rowsAffected))
	}
	return int(rowsAffected), nil
}

func (r *SQLiteRepository) ListActive(ctx context.Context) ([]models.Job, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, company, title, location, job_url, company_url, source, first_seen_at, last_seen_at, active, applied_status, notes 
		FROM jobs WHERE active = 1 
		ORDER BY first_seen_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query active jobs: %w", err)
	}
	defer rows.Close()

	var jobs []models.Job
	for rows.Next() {
		var j models.Job
		err := rows.Scan(
			&j.ID, &j.Company, &j.Title, &j.Location, &j.JobURL, &j.CompanyURL, &j.Source,
			&j.FirstSeenAt, &j.LastSeenAt, &j.Active, &j.AppliedStatus, &j.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan active job row: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

func (r *SQLiteRepository) ListAll(ctx context.Context) ([]models.Job, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, company, title, location, job_url, company_url, source, first_seen_at, last_seen_at, active, applied_status, notes 
		FROM jobs 
		ORDER BY first_seen_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query all jobs: %w", err)
	}
	defer rows.Close()

	var jobs []models.Job
	for rows.Next() {
		var j models.Job
		err := rows.Scan(
			&j.ID, &j.Company, &j.Title, &j.Location, &j.JobURL, &j.CompanyURL, &j.Source,
			&j.FirstSeenAt, &j.LastSeenAt, &j.Active, &j.AppliedStatus, &j.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job row: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

func (r *SQLiteRepository) GetStats(ctx context.Context) (total, active, inactive, applied int, err error) {
	err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM jobs").Scan(&total)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to get total stats: %w", err)
	}

	err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE active = 1").Scan(&active)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to get active stats: %w", err)
	}

	err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE active = 0").Scan(&inactive)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to get inactive stats: %w", err)
	}

	err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE applied_status != ?", models.StatusNotApplied).Scan(&applied)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to get applied stats: %w", err)
	}

	return total, active, inactive, applied, nil
}

func (r *SQLiteRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	// Normalize status to match standard casing
	normalizedStatus := ""
	switch strings.ToLower(status) {
	case "not applied", "not_applied":
		normalizedStatus = models.StatusNotApplied
	case "applied":
		normalizedStatus = models.StatusApplied
	case "interview":
		normalizedStatus = models.StatusInterview
	case "rejected":
		normalizedStatus = models.StatusRejected
	case "offer":
		normalizedStatus = models.StatusOffer
	default:
		return fmt.Errorf("invalid status %q, must be one of: not applied, applied, interview, rejected, offer", status)
	}

	res, err := r.db.ExecContext(ctx, "UPDATE jobs SET applied_status = ? WHERE id = ?", normalizedStatus, id)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no job found with ID: %s", id)
	}

	slog.Info("job status updated", slog.String("id", id), slog.String("status", normalizedStatus))
	return nil
}
