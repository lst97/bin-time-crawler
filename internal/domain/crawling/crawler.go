package crawling

import (
	"context"

	"bin-time-crawler/internal/domain/council"
)

// Crawler defines a domain service responsible for extracting council data.
type Crawler interface {
	Council() council.Council
	Crawl(ctx context.Context, location *council.Location) ([]council.CrawlResult, error)
}
