package config

import (
	"fmt"
	"os"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Business BusinessConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type BusinessConfig struct {
	AttachmentMissingThresholdHours int
	AttachmentMissingThresholdCount  int
	CompletenessWeights              CompletenessWeights
}

type CompletenessWeights struct {
	DeclarationPackageStatus float64
	InvoiceSummaryComplete   float64
	AttachmentTimeliness     float64
	ExceptionCount           float64
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "tax_review"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Business: BusinessConfig{
			AttachmentMissingThresholdHours: 48,
			AttachmentMissingThresholdCount:  3,
			CompletenessWeights: CompletenessWeights{
				DeclarationPackageStatus: 0.3,
				InvoiceSummaryComplete:  0.25,
				AttachmentTimeliness:     0.25,
				ExceptionCount:           0.2,
			},
		},
	}
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}