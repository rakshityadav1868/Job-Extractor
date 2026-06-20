# JobHunter: Personal Y Combinator Job Tracker

JobHunter is a production-quality CLI application written in Go designed to fetch software engineering jobs from the Y Combinator Jobs website, store them in a local SQLite database, and synchronize them with Google Sheets for easy tracking.

It is designed strictly for personal use, avoiding complex browser automation or AI agents. It functions as a lightweight, clean tracking system.

---

## Architecture Overview

```
                        [ Y Combinator Jobs Page ]
                                    │
                                    ▼ (net/http Scraper)
                        [ internal/fetcher ]
                                    │
                                    ▼ (goquery Parser)
                        [ internal/parser ]
                                    │
                                    ▼ (Fingerprint ID SHA256)
                        [ internal/repository ] ──► [ SQLite (jobs.db) ]
                                    │
                                    ▼
                        [ internal/sheets ] ──────► [ Google Sheets API ]
```

---

## Features

1. **Scraping**: Fetches listings from Y Combinator without browser overhead.
2. **Deduplication**: Generates a deterministic SHA256 fingerprint for each job based on `Company + Title + Job URL` as the primary key.
3. **Tracking & Staleness**: Automatically flags jobs as inactive if they have not been seen in scraper runs for over 48 hours.
4. **Google Sheets Sync**: Clears and updates a Google Sheet in bulk with columns: `Company`, `Role`, `Location`, `Job URL`, `Company URL`, `Status`, `Notes`, `First Seen`, and `Last Seen`.
5. **Cobra CLI Commands**: Simple CLI commands to interact with your local tracking state.

---

## Project Structure

```
├── cmd/
│   └── jobhunter/
│       └── main.go           # CLI runner
├── internal/
│   ├── config/
│   │   └── config.go         # Configurations loader
│   ├── models/
│   │   └── job.go            # Job data structure
│   ├── fetcher/
│   │   ├── source.go         # Scraping source interface
│   │   └── yc.go             # YC scraping client
│   ├── parser/
│   │   └── yc_parser.go      # goquery HTML parser
│   ├── repository/
│   │   └── sqlite.go         # CGO-free SQLite storage implementation
│   ├── services/
│   │   └── sync.go           # Pipeline orchestrator
│   ├── sheets/
│   │   └── client.go         # Google Sheets client
│   ├── scheduler/
│   │   └── ticker.go         # Periodic sync background loop
│   └── cli/
│       └── root.go           # Cobra Commands
├── migrations/
│   └── 0001_init.sql         # SQL Database Schema
├── data/                     # Subfolder to store local database file
├── go.mod
└── go.sum
```

---

## Database Schema

```sql
CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,          -- SHA-256(company + title + url)
    company TEXT,                 -- Company name
    title TEXT,                   -- Job role title
    location TEXT,                -- Location of the listing
    job_url TEXT UNIQUE,          -- URL path of the listing
    company_url TEXT,             -- Company home URL
    source TEXT,                  -- Discovering source (e.g. YC Jobs)
    first_seen_at DATETIME,       -- Timestamp when job was first fetched
    last_seen_at DATETIME,        -- Timestamp of last confirmation
    active BOOLEAN,               -- True if fetched in last 48 hours
    applied_status TEXT,          -- Not Applied, Applied, Interview, Rejected, Offer
    notes TEXT                    -- Notes or tracking feedback
);
```

---

## Configurations

Set these options via environment variables:

| Variable | Description | Default |
| :--- | :--- | :--- |
| `DATABASE_PATH` | File path of the SQLite database | `./data/jobs.db` |
| `GOOGLE_SHEET_ID` | Spreadsheet ID of your tracker | *Optional / None* |
| `GOOGLE_CREDENTIALS_PATH` | Path to Google Service Account Credentials JSON | *Optional / None* |
| `SYNC_INTERVAL` | Interval duration for periodic background daemon | `1h` (e.g. `2h`, `30m`) |

---

## CLI Command Usage

### 1. Synchronize Jobs
Fetch current YC job listings and update the database:
```bash
# One-time sync
./jobhunter sync

# Daemon (continuous background scheduling mode via ticker)
./jobhunter sync --daemon
```

### 2. Stats Summary
Show total, active, inactive, and applied jobs:
```bash
./jobhunter stats
```

### 3. Display Active Listings
List all current active jobs in a clean text block format:
```bash
./jobhunter list
```

### 4. Sync with Google Sheets
Manually push all local database records to your target Google Sheet:
```bash
./jobhunter sheet sync
```

### 5. Mark Job Application Status
Manually transition job statuses (`not applied`, `applied`, `interview`, `rejected`, `offer`):
```bash
./jobhunter mark <job-id> applied
./jobhunter mark <job-id> interview
```
*Note: If Google Sheets environment variables are configured, marking a status automatically pushes the update to your Google Sheet.*

---

## Development & Test

Run the unit tests:
```bash
go test -v ./...
```

Compile binary locally:
```bash
go build -o jobhunter.exe main.go
```
