package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bin-time-crawler/cmd/preprocessor/framework"
	ballarat "bin-time-crawler/cmd/preprocessor/vic/ballarat"
	"bin-time-crawler/internal/infrastructure/crawling/registry"
)

func main() {
	councilsFlag := flag.String("councils", "", "comma-separated list of council IDs to process; defaults to all supported councils")
	dataRoot := flag.String("data-root", "data/raw", "root directory containing raw inputs organised by state/council id")
	outputRoot := flag.String("output-root", "", "root directory for processed outputs (defaults to data-root)")
	cacheRoot := flag.String("cache-root", "", "directory for geocode cache files (defaults to data-root/cache)")
	stateRoot := flag.String("state-root", "", "directory for resumable processing state (defaults to data-root/state)")
	baseURL := flag.String("geocode-base-url", "http://localhost:8000", "base URL for the geocoding service")
	searchLimit := flag.Int("search-limit", 3, "number of candidates to request from the geocoding search endpoint")
	timeout := flag.Duration("request-timeout", 10*time.Second, "timeout for outbound HTTP requests")
	flag.Parse()

	cfg := framework.Config{
		DataRoot:       *dataRoot,
		OutputRoot:     *outputRoot,
		CacheRoot:      *cacheRoot,
		StateRoot:      *stateRoot,
		GeocodeBaseURL: strings.TrimRight(*baseURL, "/"),
		SearchLimit:    *searchLimit,
		RequestTimeout: *timeout,
	}

	if cfg.OutputRoot == "" {
		cfg.OutputRoot = cfg.DataRoot
	}
	if cfg.CacheRoot == "" {
		cfg.CacheRoot = filepath.Join(cfg.DataRoot, "cache")
	}
	if cfg.StateRoot == "" {
		cfg.StateRoot = filepath.Join(cfg.DataRoot, "state")
	}

	preprocessors := []framework.Preprocessor{
		ballarat.New(),
	}

	registryMap := make(map[string]framework.Preprocessor, len(preprocessors))
	orderedIDs := make([]string, 0, len(preprocessors))
	for _, pre := range preprocessors {
		id := pre.ID()
		registryMap[id] = pre
		orderedIDs = append(orderedIDs, id)
	}
	sort.Strings(orderedIDs)

	requested := orderedIDs
	if raw := strings.TrimSpace(*councilsFlag); raw != "" {
		requested = nil
		seen := make(map[string]struct{})
		for token := range strings.SplitSeq(raw, ",") {
			id := strings.TrimSpace(token)
			if id == "" {
				continue
			}
			if _, ok := registryMap[id]; !ok {
				fmt.Fprintf(os.Stderr, "preprocessor: unknown council id %q\n", id)
				os.Exit(1)
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			requested = append(requested, id)
		}
		sort.Strings(requested)
	}

	ctx := context.Background()
	for _, id := range requested {
		pre := registryMap[id]
		council, ok := registry.GetCouncil(id)
		if !ok {
			fmt.Fprintf(os.Stderr, "preprocessor: council id %q not registered in internal registry\n", id)
			os.Exit(1)
		}

		fmt.Printf("preprocessor: starting %s (%s)\n", council.Name, council.ID)
		if err := pre.Run(ctx, cfg, council); err != nil {
			fmt.Fprintf(os.Stderr, "preprocessor: %s failed: %v\n", council.ID, err)
			os.Exit(1)
		}
		fmt.Printf("preprocessor: finished %s\n", council.ID)
	}
}
