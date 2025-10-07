package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"bin-time-crawler/internal/domain/council"
)

// Repository persists crawl results as JSON documents on disk.
type Repository struct {
	outputDir string
}

// New creates a filesystem-backed repository, ensuring the target directory exists.
func New(outputDir string) (*Repository, error) {
	if outputDir == "" {
		return nil, fmt.Errorf("output directory cannot be empty")
	}

	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	return &Repository{outputDir: outputDir}, nil
}

// SaveCrawlResult writes the crawl result to a JSON file named using council and timestamp details.
func (r *Repository) SaveCrawlResult(ctx context.Context, result council.CrawlResult) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	contents, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal crawl result: %w", err)
	}

	filename := fmt.Sprintf("%s_%s.json", result.CouncilID, result.RetrievedAt.UTC().Format("20060102T150405Z"))
	path := filepath.Join(r.outputDir, filename)

	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("write crawl result: %w", err)
	}

	return nil
}
