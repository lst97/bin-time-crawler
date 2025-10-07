package council

import "context"

// Repository abstracts persistence operations for councils and their crawl results.
type Repository interface {
	SaveCrawlResult(ctx context.Context, result CrawlResult) error
}
