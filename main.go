package main

import (
	"log/slog"
	"os"

	"github.com/rakshityadav1868/Job-Extractor/internal/cli"
)

func main() {
	// Configure default structured logger to output text to standard error
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))

	// Execute CLI command tree
	cli.Execute()
}
