package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	DBType            string
	DBPath            string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	LogLevel          string
	APIKeyEnabled     bool
	APIKey            string
	ShutdownTimeout   time.Duration
	MaxConcurrentJobs int
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:              getEnv("PORT", "8080"),
		DBType:            getEnv("DB_TYPE", "sqlite"),
		DBPath:            getEnv("DB_PATH", "./data/cron-service.db"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "cronuser"),
		DBPassword:        getEnv("DB_PASSWORD", "cronpass"),
		DBName:            getEnv("DB_NAME", "cronservice"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		APIKeyEnabled:     getEnvBool("API_KEY_ENABLED", false),
		APIKey:            getEnv("API_KEY", ""),
		ShutdownTimeout:   getEnvDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		MaxConcurrentJobs: getEnvInt("MAX_CONCURRENT_JOBS", 10),
	}

	if cfg.APIKeyEnabled && cfg.APIKey == "" {
		return nil, fmt.Errorf("API_KEY_ENABLED is true but API_KEY is not set")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	if c.DBType == "postgres" {
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName)
	}
	return c.DBPath
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}
