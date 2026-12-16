package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr    string
	AppEnv      string
	DatabaseURL string
}

func Load() (Config, error) {
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is empty")
	}

	if appEnv != "development" && appEnv != "production" {
		return Config{}, fmt.Errorf("unsupported APP_ENV: %q", appEnv)
	}

	return Config{
		HTTPAddr:    httpAddr,
		AppEnv:      appEnv,
		DatabaseURL: dbURL,
	}, nil
}
