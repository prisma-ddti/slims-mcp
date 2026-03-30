package config

import (
	"os"
	"strconv"

	"github.com/rs/zerolog"
)

type Config struct {
	DBHost   string
	DBPort   int
	DBUser   string
	DBPass   string
	DBName   string
	LogLevel zerolog.Level
}

func New() (*Config, error) {
	cfg := &Config{
		DBHost:   getEnv("SLIMS_DB_HOST", "localhost"),
		DBPort:   getEnvInt("SLIMS_DB_PORT", 3306),
		DBUser:   os.Getenv("SLIMS_DB_USER"),
		DBPass:   os.Getenv("SLIMS_DB_PASS"),
		DBName:   getEnv("SLIMS_DB_NAME", "slims"),
		LogLevel: parseLogLevel(getEnv("SLIMS_LOG_LEVEL", "info")),
	}
	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}

func parseLogLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}
