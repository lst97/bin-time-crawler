package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bin-time-crawler/internal/application"
	"bin-time-crawler/internal/domain/council"
	"bin-time-crawler/internal/domain/crawling"
	"bin-time-crawler/internal/infrastructure/config"
	"bin-time-crawler/internal/infrastructure/crawling/gleneira"
	"bin-time-crawler/internal/infrastructure/logging"
	"bin-time-crawler/internal/infrastructure/persistence/filesystem"
)

func main() {
	cfg := config.Default()

	lat := flag.Float64("lat", 0, "latitude in decimal degrees (required)")
	lon := flag.Float64("lon", 0, "longitude in decimal degrees (required)")
	flag.Parse()

	var location *council.Location
	if *lat != 0 || *lon != 0 {
		loc := council.Location{Latitude: *lat, Longitude: *lon}
		if !loc.Valid() {
			log.Fatal("invalid location: lat and lon must both be non-zero when provided")
		}
		location = &loc
	}

	ctx, cancel := signalAwareContext(cfg.RunTimeout)
	defer cancel()

	repo, err := filesystem.New(cfg.OutputDir)
	if err != nil {
		log.Fatalf("initialise filesystem repository: %v", err)
	}

	logger, err := logging.New(cfg.LogDir)
	if err != nil {
		log.Fatalf("initialise logger: %v", err)
	}
	defer func() {
		if cerr := logger.Close(); cerr != nil {
			log.Printf("close logger: %v", cerr)
		}
	}()

	client := &http.Client{Timeout: cfg.HTTPTimeout}
	gl := gleneira.New(client, logger)

	service := application.NewCrawlService(repo, []crawling.Crawler{gl}, logger)

	if location != nil {
		logger.Info(ctx, "crawler run starting", "mode", "point", "location", *location)
	} else {
		logger.Info(ctx, "crawler run starting", "mode", "full")
	}

	if err := service.Run(ctx, location); err != nil {
		logger.Error(ctx, "crawler run failed", "error", err)
		log.Fatalf("crawler run failed: %v", err)
	}
	logger.Info(ctx, "crawler run completed")
}

func signalAwareContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-ctx.Done():
		}
		signal.Stop(sigCh)
		close(sigCh)
	}()

	return ctx, cancel
}
