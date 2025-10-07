package memory

import (
	"context"
	"fmt"

	"bin-time-crawler/internal/domain/council"
)

// Repository is an in-memory implementation of council.Repository for prototyping.
type Repository struct{}

// New creates a new in-memory repository.
func New() *Repository {
	return &Repository{}
}

// SaveCrawlResult currently prints the payload and can be replaced with durable storage.
func (r *Repository) SaveCrawlResult(ctx context.Context, result council.CrawlResult) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fmt.Printf("[memory] saved crawl result for %s from %s\n", result.CouncilID, result.Source)

	return nil
}
