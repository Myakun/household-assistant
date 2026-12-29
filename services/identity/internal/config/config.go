package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort int
}

const (
	envHTTPPort = "IDENTITY_APP_HTTP_PORT"
)

func Load() (Config, error) {
	cfg := Config{}
	var err error

	if cfg.HTTPPort, err = getIntEnv(envHTTPPort); err != nil {
		return Config{}, fmt.Errorf("loading failed: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("validation failed: %w", err)
	}

	return cfg, nil
}

func getEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("required environment variable %s is not set", key)
	}

	return value, nil
}

func getIntEnv(key string) (int, error) {
	valueStr, err := getEnv(key)
	if err != nil {
		return 0, err
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("parsing environment variable %s: %w", key, err)
	}

	return value, nil
}

func (cfg Config) validate() error {
	if cfg.HTTPPort < 1 || cfg.HTTPPort > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535, got: %d", envHTTPPort, cfg.HTTPPort)
	}

	return nil
}
