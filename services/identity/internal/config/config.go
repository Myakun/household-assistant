package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Database DatabaseConfig
	HTTPPort int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

const (
	envDBHost     = "IDENTITY_DB_HOST"
	envDBPort     = "IDENTITY_DB_PORT"
	envDBName     = "IDENTITY_DB_NAME"
	envDBUser     = "IDENTITY_DB_USER"
	envDBPassword = "IDENTITY_DB_PASSWORD"
	envHTTPPort   = "IDENTITY_APP_HTTP_PORT"
)

func Load() (Config, error) {
	cfg := Config{}
	var err error

	if cfg.Database, err = loadDatabase(); err != nil {
		return Config{}, fmt.Errorf("loading failed: %w", err)
	}

	if cfg.HTTPPort, err = getIntEnv(envHTTPPort); err != nil {
		return Config{}, fmt.Errorf("loading failed: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("validation failed: %w", err)
	}

	return cfg, nil
}

func loadDatabase() (DatabaseConfig, error) {
	db := DatabaseConfig{}
	var err error

	if db.Host, err = getEnv(envDBHost); err != nil {
		return DatabaseConfig{}, err
	}

	if db.Port, err = getIntEnv(envDBPort); err != nil {
		return DatabaseConfig{}, err
	}

	if db.Name, err = getEnv(envDBName); err != nil {
		return DatabaseConfig{}, err
	}

	if db.User, err = getEnv(envDBUser); err != nil {
		return DatabaseConfig{}, err
	}

	if db.Password, err = getEnv(envDBPassword); err != nil {
		return DatabaseConfig{}, err
	}

	return db, nil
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
	if err := validatePort(envHTTPPort, cfg.HTTPPort); err != nil {
		return err
	}

	return validatePort(envDBPort, cfg.Database.Port)
}

func validatePort(key string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535, got: %d", key, port)
	}

	return nil
}
