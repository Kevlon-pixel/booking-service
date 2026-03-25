package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Auth       AuthConfig
	Slots      SlotConfig
	Conference ConferenceConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SSLMode  string
}

type AuthConfig struct {
	JWTSecret string
}

type SlotConfig struct {
	HorizonDays         int
	MaintenanceInterval time.Duration
}

type ConferenceConfig struct {
	MockMode string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	dbPort, err := getEnvInt("DB_PORT", 5432)
	if err != nil {
		return nil, fmt.Errorf("parse DB_PORT: %w", err)
	}

	slotHorizonDays, err := getEnvInt("SLOT_HORIZON_DAYS", 14)
	if err != nil {
		return nil, fmt.Errorf("parse SLOT_HORIZON_DAYS: %w", err)
	}

	if slotHorizonDays <= 0 {
		return nil, fmt.Errorf("SLOT_HORIZON_DAYS must be greater than 0")
	}

	slotMaintenanceInterval, err := getEnvDuration("SLOT_MAINTENANCE_INTERVAL", 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("parse SLOT_MAINTENANCE_INTERVAL: %w", err)
	}

	if slotMaintenanceInterval <= 0 {
		return nil, fmt.Errorf("SLOT_MAINTENANCE_INTERVAL must be greater than 0")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("APP_PORT", "8080"),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "db"),
			Port:     dbPort,
			Name:     getEnv("DB_NAME", "room_booking"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Auth: AuthConfig{
			JWTSecret: getEnv("JWT_SECRET", "supersecret"),
		},
		Slots: SlotConfig{
			HorizonDays:         slotHorizonDays,
			MaintenanceInterval: slotMaintenanceInterval,
		},
		Conference: ConferenceConfig{
			MockMode: getEnv("CONFERENCE_MOCK_MODE", "success"),
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return parsed, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}

	return parsed, nil
}

func (d DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host,
		d.Port,
		d.User,
		d.Password,
		d.Name,
		d.SSLMode,
	)
}
