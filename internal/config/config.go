package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the application.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	External ExternalConfig
}

// ServerConfig contains HTTP server configuration.
type ServerConfig struct {
	Port string
	Host string
}

// DatabaseConfig contains PostgreSQL database configuration.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// AuthConfig contains authentication configuration.
type AuthConfig struct {
	JWTSecret     string
	GoogleClientID     string
	GoogleClientSecret string
	MagicLinkExpiry    int // minutes
}

// ExternalConfig contains external API configuration.
type ExternalConfig struct {
	OpenLibraryBaseURL string
	SteamAPIKey        string
	EmailSMTPHost      string
	EmailSMTPPort      string
	EmailUsername      string
	EmailPassword      string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "wyd_tracker"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Auth: AuthConfig{
			JWTSecret:          getEnv("JWT_SECRET", ""),
			GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			MagicLinkExpiry:    getEnvAsInt("MAGIC_LINK_EXPIRY_MINUTES", 15),
		},
		External: ExternalConfig{
			OpenLibraryBaseURL: getEnv("OPEN_LIBRARY_BASE_URL", "https://openlibrary.org"),
			SteamAPIKey:        getEnv("STEAM_API_KEY", ""),
			EmailSMTPHost:      getEnv("EMAIL_SMTP_HOST", ""),
			EmailSMTPPort:      getEnv("EMAIL_SMTP_PORT", "587"),
			EmailUsername:      getEnv("EMAIL_USERNAME", ""),
			EmailPassword:      getEnv("EMAIL_PASSWORD", ""),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// validate ensures required configuration values are present.
func (c *Config) validate() error {
	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	return nil
}

// getEnv retrieves an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt retrieves an environment variable as integer or returns a default value.
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}