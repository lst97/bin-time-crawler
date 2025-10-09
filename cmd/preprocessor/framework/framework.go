package framework

import (
	"context"
	"time"

	"bin-time-crawler/internal/infrastructure/crawling/registry"
)

// Config captures shared runtime options supplied to council-specific preprocessors.
type Config struct {
	// DataRoot is the base directory containing raw council inputs organised by state/council id.
	DataRoot string
	// OutputRoot is the base directory where processed JSONL outputs should be written.
	OutputRoot string
	// CacheRoot is the directory to persist geocoder cache files.
	CacheRoot string
	// StateRoot is the directory to persist resumable processing state per council.
	StateRoot string
	// GeocodeBaseURL points at the upstream geocoding service.
	GeocodeBaseURL string
	// SearchLimit specifies how many candidate results to request during geocoding.
	SearchLimit int
	// RequestTimeout bounds outbound HTTP requests to the geocoding service.
	RequestTimeout time.Duration
}

// Preprocessor represents a council-specific preprocessing pipeline.
type Preprocessor interface {
	// ID returns the registry identifier for the council (e.g. "ballarat-city").
	ID() string
	// Run executes the preprocessing workflow for the supplied council metadata.
	Run(ctx context.Context, cfg Config, council registry.CouncilResources) error
}
