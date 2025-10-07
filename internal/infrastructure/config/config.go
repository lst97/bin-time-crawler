package config

import "time"

// Config holds runtime options for the crawler service.
type Config struct {
	HTTPTimeout time.Duration
	RunTimeout  time.Duration
	OutputDir   string
	LogDir      string
}

// Default returns sensible defaults for development runs.
func Default() Config {
	return Config{
		HTTPTimeout: 15 * time.Second,
		RunTimeout:  5 * time.Minute,
		OutputDir:   "output",
		LogDir:      "logs",
	}
}
