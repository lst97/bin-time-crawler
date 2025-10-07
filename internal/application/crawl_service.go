package application

import (
	"context"
	"fmt"
	"time"

	"bin-time-crawler/internal/domain/council"
	"bin-time-crawler/internal/domain/crawling"
	"bin-time-crawler/internal/infrastructure/logging"
)

// CrawlService coordinates crawling across councils and persists the results.
type CrawlService struct {
	repo     council.Repository
	crawlers []crawling.Crawler
	logger   *logging.Logger
}

// NewCrawlService constructs the application service.
func NewCrawlService(repo council.Repository, crawlerList []crawling.Crawler, logger *logging.Logger) *CrawlService {
	return &CrawlService{
		repo:     repo,
		crawlers: crawlerList,
	}
}

// Run executes the crawl workflow across all configured councils for the provided location.
func (s *CrawlService) Run(ctx context.Context, location *council.Location) error {
	if location != nil && !location.Valid() {
		return fmt.Errorf("invalid location provided")
	}

	for _, crawler := range s.crawlers {
		if s.logger != nil {
			if location != nil {
				s.logger.Info(ctx, "starting crawler", "council", crawler.Council().Name, "latitude", location.Latitude, "longitude", location.Longitude)
			} else {
				s.logger.Info(ctx, "starting crawler", "council", crawler.Council().Name, "mode", "full")
			}
		}

		select {
		case <-ctx.Done():
			if s.logger != nil {
				s.logger.Warn(ctx, "crawl cancelled", "council", crawler.Council().Name)
			}
			return ctx.Err()
		default:
		}

		results, err := crawler.Crawl(ctx, location)
		if err != nil {
			if s.logger != nil {
				s.logger.Error(ctx, "crawler failed", "council", crawler.Council().Name, "error", err)
			}
			return fmt.Errorf("crawler %s failed: %w", crawler.Council().Name, err)
		}

		for _, result := range results {
			res := result
			if res.RetrievedAt.IsZero() {
				res.RetrievedAt = time.Now().UTC()
			}
			if location != nil && res.QueryLocation == nil {
				locCopy := *location
				res.QueryLocation = &locCopy
			}

			if err := s.repo.SaveCrawlResult(ctx, res); err != nil {
				if s.logger != nil {
					s.logger.Error(ctx, "persisting result failed", "council", crawler.Council().Name, "error", err)
				}
				return fmt.Errorf("persisting result for %s failed: %w", crawler.Council().Name, err)
			}
		}

		if s.logger != nil {
			if location != nil {
				s.logger.Info(ctx, "crawler completed", "council", crawler.Council().Name, "results", len(results))
			} else {
				s.logger.Info(ctx, "crawler completed", "council", crawler.Council().Name, "mode", "full", "results", len(results))
			}
		}
	}

	return nil
}
