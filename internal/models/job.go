package models

import "time"

// Application statuses
const (
	StatusNotApplied = "Not Applied"
	StatusApplied    = "Applied"
	StatusInterview  = "Interview"
	StatusRejected   = "Rejected"
	StatusOffer      = "Offer"
)

// Job represents a single job listing tracked by JobHunter
type Job struct {
	ID            string    `json:"id"`
	Company       string    `json:"company"`
	Title         string    `json:"title"`
	Location      string    `json:"location"`
	JobURL        string    `json:"job_url"`
	CompanyURL    string    `json:"company_url"`
	Source        string    `json:"source"`
	FirstSeenAt   time.Time `json:"first_seen_at"`
	LastSeenAt    time.Time `json:"last_seen_at"`
	Active        bool      `json:"active"`
	AppliedStatus string    `json:"applied_status"`
	Notes         string    `json:"notes"`
}
