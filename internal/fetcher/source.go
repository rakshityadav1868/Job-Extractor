package fetcher

import (
	"context"

	"github.com/rakshityadav1868/Job-Extractor/internal/models"
)

// Source defines the adapter interface for retrieving job listings from various portals
type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]models.Job, error)
}
