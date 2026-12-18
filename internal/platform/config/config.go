package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	HTTPAddress  string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddress:  env("HTTP_ADDR", ":8080"),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if rTimeout := os.Getenv("HTTP_READ_TIMEOUT"); rTimeout != "" {
		read_timeout, err := time.ParseDuration(rTimeout)
		if err != nil {
			return Config{}, fmt.Errorf("HTTP_READ_TIMEOUT: %w", err)
		}
		cfg.ReadTimeout = read_timeout
	}

	if cfg.ReadTimeout <= 0 || cfg.WriteTimeout <= 0 || cfg.IdleTimeout <= 0 {
		return Config{}, fmt.Errorf("HTTP timeout must be positive")
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
