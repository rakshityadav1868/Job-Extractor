package config

import (
	"log"
	"os"
	"time"
)

// Config holds all config settings for JobHunter, loaded from environment variables
type Config struct {
	DatabasePath          string
	GoogleSheetID         string
	SyncInterval          time.Duration
	GoogleCredentialsPath string
}

// Load reads config from environment variables, using sensible defaults
func Load() *Config {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./data/jobs.db"
	}

	sheetID := os.Getenv("GOOGLE_SHEET_ID")

	intervalStr := os.Getenv("SYNC_INTERVAL")
	syncInterval := 1 * time.Hour
	if intervalStr != "" {
		parsed, err := time.ParseDuration(intervalStr)
		if err != nil {
			log.Printf("WARNING: Invalid SYNC_INTERVAL %q: %v. Defaulting to 1 hour.", intervalStr, err)
		} else {
			syncInterval = parsed
		}
	}

	credsPath := os.Getenv("GOOGLE_CREDENTIALS_PATH")

	return &Config{
		DatabasePath:          dbPath,
		GoogleSheetID:         sheetID,
		SyncInterval:          syncInterval,
		GoogleCredentialsPath: credsPath,
	}
}
