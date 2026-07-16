package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type StorageKind string

const (
	StorageMemory   StorageKind = "memory"
	StoragePostgres StorageKind = "postgres"
)

type Config struct {
	Storage         StorageKind
	HTTPAddr        string
	DatabaseURL     string
	ShutdownTimeout time.Duration
	AutoMigrate     bool
}

func Load() (Config, error) {
	cfg := Config{
		Storage:         StorageKind(getenv("STORAGE", string(StorageMemory))),
		HTTPAddr:        getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ShutdownTimeout: 10 * time.Second,
		AutoMigrate:     getenvBool("AUTO_MIGRATE", true),
	}

	switch cfg.Storage {
	case StorageMemory:
	case StoragePostgres:
		if cfg.DatabaseURL == "" {
			return Config{}, fmt.Errorf("DATABASE_URL is required when STORAGE=postgres")
		}
	default:
		return Config{}, fmt.Errorf("unknown STORAGE %q (want %q or %q)", cfg.Storage, StorageMemory, StoragePostgres)
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "":
		return fallback
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
