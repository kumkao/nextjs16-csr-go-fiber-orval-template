package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort            string
	AppURL             string
	AllowedOrigins     string
	SessionSecret      string
	DatabaseURL        string
	GoogleClientID     string
	GoogleClientSecret string
	GithubClientID     string
	GithubClientSecret string
	JWT                JWTConfig
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

func Load() Config {
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("APP_URL", "http://localhost:8080")
	viper.SetDefault("ALLOWED_ORIGINS", "http://localhost:3000")
	viper.SetDefault("SESSION_SECRET", "dev-session-secret")
	viper.SetDefault("DATABASE_URL", "postgres://wms:wms@localhost:5432/wms?sslmode=disable")
	viper.SetDefault("GOOGLE_CLIENT_ID", "")
	viper.SetDefault("GOOGLE_CLIENT_SECRET", "")
	viper.SetDefault("GITHUB_CLIENT_ID", "")
	viper.SetDefault("GITHUB_CLIENT_SECRET", "")
	viper.SetDefault("JWT_SECRET", "dev-secret-change-me")
	viper.SetDefault("JWT_ACCESS_EXPIRY", "15m")
	viper.SetDefault("JWT_REFRESH_EXPIRY", "7d")
	viper.AutomaticEnv()

	return Config{
		AppPort:            viper.GetString("APP_PORT"),
		AppURL:             viper.GetString("APP_URL"),
		AllowedOrigins:     viper.GetString("ALLOWED_ORIGINS"),
		SessionSecret:      viper.GetString("SESSION_SECRET"),
		DatabaseURL:        viper.GetString("DATABASE_URL"),
		GoogleClientID:     viper.GetString("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: viper.GetString("GOOGLE_CLIENT_SECRET"),
		GithubClientID:     viper.GetString("GITHUB_CLIENT_ID"),
		GithubClientSecret: viper.GetString("GITHUB_CLIENT_SECRET"),
		JWT: JWTConfig{
			Secret:        viper.GetString("JWT_SECRET"),
			AccessExpiry:  viper.GetDuration("JWT_ACCESS_EXPIRY"),
			RefreshExpiry: viper.GetDuration("JWT_REFRESH_EXPIRY"),
		},
	}
}
