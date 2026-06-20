-- migrations/0001_init.sql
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
);
