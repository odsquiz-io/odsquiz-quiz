package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	JWTSecret  string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	OriginToken  string // Secret the Cloudflare Worker sends on API requests; the check is off when empty
	AuthURL      string // Base URL of the auth service
	ServiceToken string // Secret sent and required on internal requests between the services
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load()

	cfg := &Config{
		Port:       os.Getenv("PORT"),
		JWTSecret:  os.Getenv("JWTSecret"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		OriginToken:  os.Getenv("ORIGIN_TOKEN"),
		AuthURL:      os.Getenv("AUTH_API_URL"),
		ServiceToken: os.Getenv("SERVICE_TOKEN"),
	}
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = os.Getenv("DBSSLMode")
	}
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "require"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("missing required JWTSecret environment variable")
	}
	if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("missing required database environment variables")
	}
	if cfg.AuthURL == "" || cfg.ServiceToken == "" {
		return nil, fmt.Errorf("missing required service environment variables")
	}

	return cfg, nil
}
