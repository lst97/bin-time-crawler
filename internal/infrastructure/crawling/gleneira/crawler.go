package gleneira

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bin-time-crawler/internal/domain/council"
	"bin-time-crawler/internal/domain/crawling"
	"bin-time-crawler/internal/infrastructure/crawling/bininfo"
	"bin-time-crawler/internal/infrastructure/logging"
)

// Crawler implements the crawling.Crawler interface for Glen Eira City Council.
type Crawler struct {
	client         *http.Client
	logger         *logging.Logger
	binInfoFetcher *bininfo.Fetcher
}

// Ensure Crawler satisfies the interface at compile time.
var _ crawling.Crawler = (*Crawler)(nil)

// New creates a Glen Eira crawler adapter.
func New(client *http.Client, logger *logging.Logger) *Crawler {
	if client == nil {
		client = &http.Client{}
	}

	return &Crawler{
		client:         client,
		logger:         logger,
		binInfoFetcher: bininfo.NewFetcher(client, logger),
	}
}

// Council returns the council metadata served by this crawler.
func (c *Crawler) Council() council.Council {
	return council.Council{
		ID:      council.ID("glen-eira"),
		Name:    "Glen Eira City Council",
		State:   "VIC",
		Website: "https://www.gleneira.vic.gov.au",
	}
}

// Crawl executes the extraction workflow for Glen Eira using the published GeoJSON dataset.
func (c *Crawler) Crawl(ctx context.Context, location *council.Location) ([]council.CrawlResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if c.logger != nil {
		if location != nil {
			c.logger.Info(ctx, "crawler started", "council", c.Council().Name, "latitude", location.Latitude, "longitude", location.Longitude)
		} else {
			c.logger.Info(ctx, "crawler started", "council", c.Council().Name, "mode", "full")
		}
	} else {
		fmt.Println("[crawler] Glen Eira crawl started")
	}

	collections, err := c.fetchDatasets(ctx)
	if err != nil {
		if c.logger != nil {
			c.logger.Error(ctx, "dataset fetch failed", "error", err)
		} else {
			fmt.Println("[crawler] dataset fetch failed", err)
		}
		return nil, err
	}

	info := c.Council()

	binInfo, binErr := c.binInfoFetcher.Fetch(ctx, gleneiraResources)
	if binErr != nil {
		if c.logger != nil {
			c.logger.Warn(ctx, "bin info fetch had errors", "council", info.Name, "error", binErr)
		} else {
			fmt.Println("[crawler] bin info fetch warning", binErr)
		}
	}

	if location == nil {
		return c.resultsForAllFeatures(ctx, info, collections, binInfo)
	}

	resCollection, ok := collections[residentialConfig.Key]
	if !ok {
		return nil, fmt.Errorf("residential dataset unavailable")
	}

	feature, err := findFeatureForLocation(resCollection.Features, *location)
	if err != nil {
		if c.logger != nil {
			c.logger.Error(ctx, "no residential feature for location", "latitude", location.Latitude, "longitude", location.Longitude, "error", err)
		} else {
			fmt.Println("[crawler] no residential feature found for location")
		}
		return nil, err
	}

	var commercialFeature *GeoJSONFeature
	if comCollection, ok := collections[commercialConfig.Key]; ok {
		if cf, err := findFeatureForLocation(comCollection.Features, *location); err == nil {
			commercialFeature = &cf
		} else if c.logger != nil {
			c.logger.Warn(ctx, "no commercial feature for location", "latitude", location.Latitude, "longitude", location.Longitude, "error", err)
		} else {
			fmt.Println("[crawler] no commercial feature found for location")
		}
	}

	result := c.buildResult(info, feature, commercialFeature, location, binInfo)

	if c.logger != nil {
		c.logger.Info(ctx, "crawler completed", "council", info.Name, "feature", feature.ID)
	} else {
		fmt.Printf("[crawler] Glen Eira crawl completed for feature %s\n", feature.ID)
	}

	return []council.CrawlResult{result}, nil
}

func (c *Crawler) resultsForAllFeatures(ctx context.Context, info council.Council, collections map[string]GeoJSONCollection, binInfo map[string]any) ([]council.CrawlResult, error) {
	payload := make(map[string]any, len(datasetConfigs))

	for _, cfg := range datasetConfigs {
		collection, ok := collections[cfg.Key]
		if !ok {
			continue
		}

		section := map[string]any{}
		regions := make([]map[string]any, 0, len(collection.Features))
		for _, feature := range collection.Features {
			regions = append(regions, cfg.BuildRegion(feature))
		}
		section["regions"] = regions

		if cfg.IncludeContact && len(collection.Features) > 0 {
			if contact := buildContactInfo(collection.Features[0]); contact != nil {
				section["contact"] = contact
			}
		}
		if cfg.IncludeLinks && len(collection.Features) > 0 {
			if links := buildLinksInfo(collection.Features[0]); len(links) > 0 {
				section["links"] = links
			}
		}

		payload[cfg.Key] = section
	}

	if _, ok := payload[residentialConfig.Key]; !ok {
		payload[residentialConfig.Key] = map[string]any{"regions": []any{}}
	}

	if len(binInfo) > 0 {
		payload["binInformation"] = binInfo
	}

	if c.logger != nil {
		resCount := 0
		if resCollection, ok := collections[residentialConfig.Key]; ok {
			resCount = len(resCollection.Features)
		}
		comCount := 0
		if comCollection, ok := collections[commercialConfig.Key]; ok {
			comCount = len(comCollection.Features)
		}
		c.logger.Info(ctx, "full dataset returned", "council", info.Name, "residentialRegions", resCount, "commercialRegions", comCount)
	}

	return []council.CrawlResult{
		{
			CouncilID: info.ID,
			Source:    combinedDatasetSources,
			Payload:   payload,
		},
	}, nil
}

func (c *Crawler) buildResult(info council.Council, residentialFeature GeoJSONFeature, commercialFeature *GeoJSONFeature, location *council.Location, binInfo map[string]any) council.CrawlResult {
	payload := map[string]any{}

	residentialSection := residentialConfig.BuildRegion(residentialFeature)
	if residentialConfig.IncludeContact {
		if contact := buildContactInfo(residentialFeature); contact != nil {
			residentialSection["contact"] = contact
		}
	}
	if residentialConfig.IncludeLinks {
		if links := buildLinksInfo(residentialFeature); len(links) > 0 {
			residentialSection["links"] = links
		}
	}
	payload[residentialConfig.Key] = residentialSection

	if commercialFeature != nil {
		commercialSection := commercialConfig.BuildRegion(*commercialFeature)
		if commercialConfig.IncludeContact {
			if contact := buildContactInfo(*commercialFeature); contact != nil {
				commercialSection["contact"] = contact
			}
		}
		if commercialConfig.IncludeLinks {
			if links := buildLinksInfo(*commercialFeature); len(links) > 0 {
				commercialSection["links"] = links
			}
		}
		payload[commercialConfig.Key] = commercialSection
	}

	if len(binInfo) > 0 {
		payload["binInformation"] = binInfo
	}

	result := council.CrawlResult{
		CouncilID:   info.ID,
		Source:      combinedDatasetSources,
		Payload:     payload,
		RetrievedAt: time.Now().UTC(),
	}

	if location != nil {
		locCopy := *location
		result.QueryLocation = &locCopy
	}

	return result
}

