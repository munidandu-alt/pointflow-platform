// Package config loads tile-worker settings from the environment.
package config

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Config for the tile-worker process.
type Config struct {
	KafkaBrokers []string // KAFKA_BROKERS, comma-separated (host: localhost:29092, compose: kafka:9092)
	GroupID      string   // KAFKA_GROUP_ID
	S3Endpoint   string   // S3_ENDPOINT, empty = AWS S3
	AWSRegion    string   // AWS_REGION
	Workers      int      // WORKERS, default NumCPU
}

// Load reads Config from env with local-dev defaults.
func Load() (Config, error) {
	c := Config{
		KafkaBrokers: strings.Split(env("KAFKA_BROKERS", "localhost:29092"), ","),
		GroupID:      env("KAFKA_GROUP_ID", "tile-worker"),
		S3Endpoint:   os.Getenv("S3_ENDPOINT"),
		AWSRegion:    env("AWS_REGION", "ap-southeast-2"),
		Workers:      runtime.NumCPU(),
	}
	if w := os.Getenv("WORKERS"); w != "" {
		n, err := strconv.Atoi(w)
		if err != nil || n < 1 {
			return c, fmt.Errorf("config: WORKERS must be a positive integer, got %q", w)
		}
		c.Workers = n
	}
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
