// Package logutil sets up the default slog logger to write JSON both to a
// timestamped file under logs/ and to stdout.
package logutil

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

const dir = "logs"

// Start has the default slog logger write from level up, as JSON, both to stdout and to a file under logs/ in the
// working directory, named after the current time. What the log package prints goes there too, as records of that level.
//
// The function returned closes the file: call it last. What is logged after it goes to stdout alone.
func Start(ctx context.Context, level slog.Level) (func() error, error) {
	slog.SetLogLoggerLevel(level)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("creating log directory: %w", err)
	}

	path := filepath.Join(dir, time.Now().Format("20060102_150405")+".log")

	// Append, as a program started again within the second finds the file of the run before.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("opening log file: %w", err)
	}

	// Set the default logger to use a combined handler that writes to both the file and stdout
	slog.SetDefault(slog.New(slog.NewMultiHandler(
		slog.NewJSONHandler(file, &slog.HandlerOptions{Level: level}),
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}),
	)))

	slog.InfoContext(ctx, "logging initialized", "path", path)

	return func() error {
		slog.InfoContext(ctx, "closing log file", "path", path)
		return file.Close()
	}, nil
}
