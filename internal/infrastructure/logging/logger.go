package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// Logger wraps a slog logger that writes to console and file simultaneously.
type Logger struct {
	*slog.Logger
	file *os.File
}

// New creates a new logger instance. All logs are written to stdout and to a timestamped file under logDir.
func New(logDir string) (*Logger, error) {
	if logDir == "" {
		return nil, fmt.Errorf("log directory cannot be empty")
	}

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	filename := fmt.Sprintf("crawler_%s.log", time.Now().UTC().Format("20060102T150405Z"))
	path := filepath.Join(logDir, filename)

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	handler := slog.NewTextHandler(io.MultiWriter(os.Stdout, file), &slog.HandlerOptions{Level: slog.LevelInfo})

	return &Logger{
		Logger: slog.New(handler),
		file:   file,
	}, nil
}

// Close releases the underlying file handle.
func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}

	return l.file.Close()
}

// Info logs at info level with context convenience.
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.Logger.InfoContext(ctx, msg, args...)
}

// Warn logs at warn level with context convenience.
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.Logger.WarnContext(ctx, msg, args...)
}

// Error logs at error level with context convenience.
func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	l.Logger.ErrorContext(ctx, msg, args...)
}

// WarnExtraFields logs a warning for unexpected JSON fields.
func (l *Logger) WarnExtraFields(ctx context.Context, entity string, fields []string) {
	if l == nil {
		return
	}
	l.Warn(ctx, "extra fields present", "entity", entity, "fields", fields)
}

// ErrorMissingFields logs an error for missing required JSON fields.
func (l *Logger) ErrorMissingFields(ctx context.Context, entity string, fields []string) {
	if l == nil {
		return
	}
	l.Error(ctx, "missing required fields", "entity", entity, "fields", fields)
}
