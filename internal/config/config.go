package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBName     string
	DBUser     string
	DBPassword string
}

func Load() (Config, error) {
	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))

	if err != nil {
		return Config{}, fmt.Errorf("failed to parse DB_PORT: %w", err)
	}

	if dbPort <= 0 || dbPort > 65535 {
		return Config{}, fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	dbHost := strings.TrimSpace(os.Getenv("DB_HOST"))

	if dbHost == "" {
		return Config{}, fmt.Errorf("DB_HOST is required")
	}

	dbName := strings.TrimSpace(os.Getenv("DB_NAME"))

	if dbName == "" {
		return Config{}, fmt.Errorf("DB_NAME is required")
	}

	dbUser := strings.TrimSpace(os.Getenv("DB_USER"))

	if dbUser == "" {
		return Config{}, fmt.Errorf("DB_USER is required")
	}

	// a password can legitimately contain leading or trailing whitespace
	dbPassword := os.Getenv("DB_PASSWORD")

	if strings.TrimSpace(dbPassword) == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD is required")
	}

	config := Config{
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBName:     dbName,
		DBUser:     dbUser,
		DBPassword: dbPassword,
	}

	return config, nil
}
