package cli

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"github.com/rakshityadav1868/Job-Extractor/internal/config"
	"github.com/rakshityadav1868/Job-Extractor/internal/fetcher"
	"github.com/rakshityadav1868/Job-Extractor/internal/repository"
	"github.com/rakshityadav1868/Job-Extractor/internal/scheduler"
	"github.com/rakshityadav1868/Job-Extractor/internal/services"
	"github.com/rakshityadav1868/Job-Extractor/internal/sheets"
)

var (
	cfgFile   string
	daemonOpt bool
)

var RootCmd = &cobra.Command{
	Use:   "jobhunter",
	Short: "JobHunter is a personal CLI job discoverer and tracker for YC startups",
	Long:  `JobHunter automates fetching jobs from Y Combinator, stores them in SQLite, and syncs them to Google Sheets.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.AddCommand(syncCmd)
	RootCmd.AddCommand(listCmd)
	RootCmd.AddCommand(statsCmd)
	RootCmd.AddCommand(sheetCmd)
	RootCmd.AddCommand(markCmd)

	syncCmd.Flags().BoolVarP(&daemonOpt, "daemon", "d", false, "Run in background daemon mode with ticker scheduler")
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Fetch latest jobs and update local SQLite database",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		repo, err := repository.NewSQLiteRepository(cfg.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer repo.Close()

		ycSource := fetcher.NewYCSource("")
		syncSvc := services.NewSyncService(repo, ycSource, cfg)
		ctx := cmd.Context()

		if daemonOpt {
			sched := scheduler.NewScheduler(syncSvc, cfg.SyncInterval)
			sched.Start(ctx)
			return nil
		}

		return syncSvc.RunSync(ctx)
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all active job listings",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		repo, err := repository.NewSQLiteRepository(cfg.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer repo.Close()

		jobs, err := repo.ListActive(cmd.Context())
		if err != nil {
			return fmt.Errorf("failed to query active jobs: %w", err)
		}

		if len(jobs) == 0 {
			fmt.Println("No active jobs found. Run 'jobhunter sync' first.")
			return nil
		}

		fmt.Printf("Active Jobs (%d):\n", len(jobs))
		fmt.Println("==========================================================================================================")
		for _, j := range jobs {
			fmt.Printf("ID:       %s\n", j.ID)
			fmt.Printf("Company:  %s\n", j.Company)
			fmt.Printf("Role:     %s\n", j.Title)
			fmt.Printf("Location: %s\n", j.Location)
			fmt.Printf("Job URL:  %s\n", j.JobURL)
			if j.CompanyURL != "" {
				fmt.Printf("Comp URL: %s\n", j.CompanyURL)
			}
			fmt.Printf("Status:   [%s]\n", j.AppliedStatus)
			if j.Notes != "" {
				fmt.Printf("Notes:    %s\n", j.Notes)
			}
			fmt.Println("----------------------------------------------------------------------------------------------------------")
		}
		return nil
	},
}

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show job tracking statistics",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		repo, err := repository.NewSQLiteRepository(cfg.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer repo.Close()

		total, active, inactive, applied, err := repo.GetStats(cmd.Context())
		if err != nil {
			return fmt.Errorf("failed to query database stats: %w", err)
		}

		fmt.Println("Job Tracker Statistics")
		fmt.Println("======================")
		fmt.Printf("Total Tracked:  %d\n", total)
		fmt.Printf("Active Jobs:    %d\n", active)
		fmt.Printf("Inactive Jobs:  %d\n", inactive)
		fmt.Printf("Applied Jobs:   %d\n", applied)
		return nil
	},
}

// sheetCmd is the namespace command for sheet functions
var sheetCmd = &cobra.Command{
	Use:   "sheet",
	Short: "Google Sheets related operations",
}

var sheetSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Push all database records to Google Sheets",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		if cfg.GoogleSheetID == "" || cfg.GoogleCredentialsPath == "" {
			return fmt.Errorf("GOOGLE_SHEET_ID and GOOGLE_CREDENTIALS_PATH must be set in your environment")
		}

		repo, err := repository.NewSQLiteRepository(cfg.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer repo.Close()

		sheetsClient, err := sheets.NewClient(cfg.GoogleCredentialsPath, cfg.GoogleSheetID)
		if err != nil {
			return fmt.Errorf("failed to initialize Google Sheets client: %w", err)
		}

		allJobs, err := repo.ListAll(cmd.Context())
		if err != nil {
			return fmt.Errorf("failed to query jobs from database: %w", err)
		}

		err = sheetsClient.SyncJobs(cmd.Context(), allJobs)
		if err != nil {
			return fmt.Errorf("failed to sync to Google Sheets: %w", err)
		}

		fmt.Println("Successfully synchronized database to Google Sheets.")
		return nil
	},
}

func init() {
	sheetCmd.AddCommand(sheetSyncCmd)
}

var markCmd = &cobra.Command{
	Use:   "mark <job-id> <status>",
	Short: "Update the application status of a job (not applied, applied, interview, rejected, offer)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		jobID := args[0]
		status := args[1]

		cfg := config.Load()
		repo, err := repository.NewSQLiteRepository(cfg.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer repo.Close()

		err = repo.UpdateStatus(cmd.Context(), jobID, status)
		if err != nil {
			return fmt.Errorf("failed to update job status: %w", err)
		}

		// Proactively trigger a Google Sheets sync if credentials are configured
		if cfg.GoogleSheetID != "" && cfg.GoogleCredentialsPath != "" {
			slog.Info("syncing to Google Sheets after status update")
			sheetsClient, err := sheets.NewClient(cfg.GoogleCredentialsPath, cfg.GoogleSheetID)
			if err == nil {
				allJobs, err := repo.ListAll(cmd.Context())
				if err == nil {
					_ = sheetsClient.SyncJobs(cmd.Context(), allJobs)
				}
			}
		}

		fmt.Printf("Successfully updated job %s status to: %s\n", jobID, status)
		return nil
	},
}
