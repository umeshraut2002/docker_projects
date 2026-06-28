package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv appEnv
	Database dbConfig
	BaseURL  string
}

type appEnv struct {
	Port    string
	GinMode string
}

type dbConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
	TimeZone string
}

func Load() Config {
	// Load .env if present (development convenience). Production can rely on real env vars.
	_ = godotenv.Load()

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = "8080"
	}

	mode := strings.TrimSpace(os.Getenv("GIN_MODE"))
	if mode == "" {
		mode = "release"
	}
	// Allow common variants.
	mode = strings.ToLower(mode)
	if mode != "release" && mode != "debug" && mode != "test" {
		mode = "release"
	}

	dbCfg := dbConfig{
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Port:     strings.TrimSpace(os.Getenv("DB_PORT")),
		Name:     strings.TrimSpace(os.Getenv("DB_NAME")),
		User:     strings.TrimSpace(os.Getenv("DB_USER")),
		Password: os.Getenv("DB_PASSWORD"),
		SSLMode:  strings.TrimSpace(os.Getenv("DB_SSLMODE")),
		TimeZone: strings.TrimSpace(os.Getenv("DB_TIMEZONE")),
	}

	if dbCfg.Port == "" {
		dbCfg.Port = "5432"
	}
	if dbCfg.SSLMode == "" {
		dbCfg.SSLMode = "disable"
	}
	if dbCfg.TimeZone == "" {
		dbCfg.TimeZone = "UTC"
	}

	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")

	return Config{
		AppEnv: appEnv{Port: port, GinMode: mode},
		Database: dbCfg,
		BaseURL:  baseURL,
	}
}

func (c Config) Address() string {
	return fmt.Sprintf(":%s", c.AppEnv.Port)
}

func (c Config) Validate() error {
	missing := []string{}
	if strings.TrimSpace(c.Database.Host) == "" {
		missing = append(missing, "DB_HOST")
	}
	if strings.TrimSpace(c.Database.Name) == "" {
		missing = append(missing, "DB_NAME")
	}
	if strings.TrimSpace(c.Database.User) == "" {
		missing = append(missing, "DB_USER")
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		missing = append(missing, "BASE_URL")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}
	return nil
}

