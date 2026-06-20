package repository

import (
	"context"
	"testing"
	"time"

	"github.com/rakshityadav1868/Job-Extractor/internal/models"
)

func TestSQLiteRepository(t *testing.T) {
	ctx := context.Background()

	// Use :memory: database for testing
	repo, err := NewSQLiteRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to initialize memory SQLite: %v", err)
	}
	defer repo.Close()

	// Test Fingerprint Generation
	id1 := GenerateJobID("Google", "SWE", "http://google.com/job1")
	id2 := GenerateJobID("Google ", " swe", "HTTP://google.com/job1  ")
	if id1 != id2 {
		t.Errorf("Expected identical IDs from normalization, got %s and %s", id1, id2)
	}

	// Test Insert (Upsert new job)
	job := &models.Job{
		Company:    "Stripe",
		Title:      "Backend Engineer",
		Location:   "San Francisco",
		JobURL:     "https://stripe.com/jobs/1",
		CompanyURL: "https://stripe.com",
		Source:     "YC Jobs",
	}

	inserted, updated, err := repo.Upsert(ctx, job)
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if !inserted || updated {
		t.Errorf("Expected inserted=true, updated=false, got inserted=%v, updated=%v", inserted, updated)
	}

	// Verify DB state
	activeJobs, err := repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive failed: %v", err)
	}
	if len(activeJobs) != 1 {
		t.Fatalf("Expected 1 active job, got %d", len(activeJobs))
	}
	if activeJobs[0].Company != "Stripe" || activeJobs[0].AppliedStatus != models.StatusNotApplied {
		t.Errorf("Fetched job fields incorrect: %+v", activeJobs[0])
	}

	// Test Update (Upsert same job again)
	inserted, updated, err = repo.Upsert(ctx, job)
	if err != nil {
		t.Fatalf("Upsert update failed: %v", err)
	}
	if inserted || !updated {
		t.Errorf("Expected inserted=false, updated=true, got inserted=%v, updated=%v", inserted, updated)
	}

	// Test stats
	total, active, inactive, applied, err := repo.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats failed: %v", err)
	}
	if total != 1 || active != 1 || inactive != 0 || applied != 0 {
		t.Errorf("Expected stats (1, 1, 0, 0), got (%d, %d, %d, %d)", total, active, inactive, applied)
	}

	// Test UpdateStatus
	err = repo.UpdateStatus(ctx, job.ID, "applied")
	if err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	_, _, _, applied, err = repo.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats after update failed: %v", err)
	}
	if applied != 1 {
		t.Errorf("Expected applied stats = 1, got %d", applied)
	}

	// Test invalid status
	err = repo.UpdateStatus(ctx, job.ID, "badstatus")
	if err == nil {
		t.Error("Expected error when updating to invalid status, got nil")
	}

	// Test MarkStaleJobsInactive
	// Insert another job that has a last_seen_at older than 48 hours
	oldJob := &models.Job{
		Company:    "Airbnb",
		Title:      "Frontend dev",
		Location:   "Remote",
		JobURL:     "https://airbnb.com/jobs/2",
		CompanyURL: "https://airbnb.com",
		Source:     "YC Jobs",
	}
	_, _, err = repo.Upsert(ctx, oldJob)
	if err != nil {
		t.Fatalf("Upsert old job failed: %v", err)
	}

	// Manually update last_seen_at in DB for oldJob to make it stale
	oldJobID := GenerateJobID(oldJob.Company, oldJob.Title, oldJob.JobURL)
	staleTime := time.Now().UTC().Add(-50 * time.Hour)
	_, err = repo.db.ExecContext(ctx, "UPDATE jobs SET last_seen_at = ? WHERE id = ?", staleTime, oldJobID)
	if err != nil {
		t.Fatalf("Failed to force update last_seen_at for stale test: %v", err)
	}

	// Mark stale jobs inactive (threshold 48h)
	affected, err := repo.MarkStaleJobsInactive(ctx, 48)
	if err != nil {
		t.Fatalf("MarkStaleJobsInactive failed: %v", err)
	}
	if affected != 1 {
		t.Errorf("Expected 1 job marked inactive, got %d", affected)
	}

	// Get stats again
	total, active, inactive, applied, err = repo.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats after stale check failed: %v", err)
	}
	if total != 2 || active != 1 || inactive != 1 {
		t.Errorf("Expected stats (2, 1, 1, _), got (%d, %d, %d, %d)", total, active, inactive, applied)
	}
}
