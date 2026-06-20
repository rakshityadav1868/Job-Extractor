package fetcher

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/rakshityadav1868/Job-Extractor/internal/models"
	"github.com/rakshityadav1868/Job-Extractor/internal/parser"
)

type YCSource struct {
	URL        string
	HTTPClient *http.Client
}

// NewYCSource creates a YC jobs scraper source adapter
func NewYCSource(url string) *YCSource {
	if url == "" {
		url = "https://www.ycombinator.com/jobs"
	}
	return &YCSource{
		URL: url,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (y *YCSource) Name() string {
	return "YC Jobs"
}

func (y *YCSource) Fetch(ctx context.Context) ([]models.Job, error) {
	slog.Info("fetching jobs", slog.String("source", y.Name()), slog.String("url", y.URL))

	var bodyBytes []byte
	var err error
	maxRetries := 3
	backoff := 500 * time.Millisecond

	for attempt := 1; attempt <= maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		req, reqErr := http.NewRequestWithContext(ctx, "GET", y.URL, nil)
		if reqErr != nil {
			return nil, fmt.Errorf("failed to create request: %w", reqErr)
		}

		// Standard browser User-Agent
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.5")

		resp, respErr := y.HTTPClient.Do(req)
		if respErr != nil {
			err = respErr
			slog.Warn("failed HTTP request attempt",
				slog.Int("attempt", attempt),
				slog.String("source", y.Name()),
				slog.Any("error", respErr),
			)
			time.Sleep(backoff)
			backoff *= 2
			continue
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
			err = fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
			slog.Warn("server error status code returned",
				slog.Int("attempt", attempt),
				slog.Int("status_code", resp.StatusCode),
			)
			time.Sleep(backoff)
			backoff *= 2
			continue
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected status code: %d %s", resp.StatusCode, resp.Status)
		}

		bodyBytes, err = io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}
		break
	}

	if err != nil && len(bodyBytes) == 0 {
		slog.Error("failed to fetch source", slog.String("source", y.Name()), slog.Any("error", err))
		return nil, fmt.Errorf("all fetch attempts failed: %w", err)
	}

	// Parse HTML contents into models
	jobs, err := parser.ParseYCJobs(bytes.NewReader(bodyBytes))
	if err != nil {
		slog.Error("failed to parse jobs HTML", slog.String("source", y.Name()), slog.Any("error", err))
		return nil, err
	}

	slog.Info("parsed jobs successfully", slog.String("source", y.Name()), slog.Int("count", len(jobs)))
	return jobs, nil
}
