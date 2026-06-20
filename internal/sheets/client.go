package sheets

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/rakshityadav1868/Job-Extractor/internal/models"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type Client struct {
	srv     *sheets.Service
	sheetID string
}

// NewClient initializes a Google Sheets client using service account credentials
func NewClient(credsPath string, sheetID string) (*Client, error) {
	if sheetID == "" {
		return nil, fmt.Errorf("sheet ID is required")
	}

	if credsPath == "" {
		return nil, fmt.Errorf("credentials path is required")
	}

	if _, err := os.Stat(credsPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("credentials file does not exist at path: %s", credsPath)
	}

	ctx := context.Background()
	srv, err := sheets.NewService(ctx, option.WithCredentialsFile(credsPath), option.WithScopes(sheets.SpreadsheetsScope))
	if err != nil {
		return nil, fmt.Errorf("failed to create Google Sheets service: %w", err)
	}

	return &Client{
		srv:     srv,
		sheetID: sheetID,
	}, nil
}

// SyncJobs writes the provided list of jobs to Google Sheets, replacing all existing content
func (c *Client) SyncJobs(ctx context.Context, jobs []models.Job) error {
	slog.Info("syncing to Google Sheets", slog.String("sheet_id", c.sheetID), slog.Int("job_count", len(jobs)))

	// 1. Prepare values grid (headers + jobs data)
	headers := []interface{}{
		"Company",
		"Role",
		"Location",
		"Job URL",
		"Company URL",
		"Status",
		"Notes",
		"First Seen",
		"Last Seen",
	}

	values := [][]interface{}{headers}

	for _, j := range jobs {
		row := []interface{}{
			j.Company,
			j.Title,
			j.Location,
			j.JobURL,
			j.CompanyURL,
			j.AppliedStatus,
			j.Notes,
			j.FirstSeenAt.Local().Format("2006-01-02 15:04:05"),
			j.LastSeenAt.Local().Format("2006-01-02 15:04:05"),
		}
		values = append(values, row)
	}

	// 2. Clear sheet to prevent remnants of old jobs
	// We clear the first tab (usually Sheet1, range "A1:I10000" or similar)
	clearRange := "Sheet1!A1:I10000"
	_, err := c.srv.Spreadsheets.Values.Clear(c.sheetID, clearRange, &sheets.ClearValuesRequest{}).Context(ctx).Do()
	if err != nil {
		// If "Sheet1" does not exist, try default "A1:I10000"
		slog.Warn("failed to clear Sheet1 range, trying default range", slog.Any("error", err))
		clearRange = "A1:I10000"
		_, err = c.srv.Spreadsheets.Values.Clear(c.sheetID, clearRange, &sheets.ClearValuesRequest{}).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to clear spreadsheet: %w", err)
		}
	}

	// 3. Write data to the spreadsheet
	writeRange := strings.Split(clearRange, "!")[0] + "!A1"
	valueRange := &sheets.ValueRange{
		Values: values,
	}

	_, err = c.srv.Spreadsheets.Values.Update(c.sheetID, writeRange, valueRange).
		ValueInputOption("RAW").
		Context(ctx).
		Do()
	if err != nil {
		return fmt.Errorf("failed to write values to sheet: %w", err)
	}

	slog.Info("Google Sheet sync completed successfully", slog.Int("rows_written", len(values)))
	return nil
}
