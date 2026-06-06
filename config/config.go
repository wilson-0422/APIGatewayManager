package config

import (
	"os"
)

type Config struct {
	ServerPort  string
	DatabaseDSN string
	SessionKey  string
	AppName     string
}

func Load() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DatabaseDSN: getEnv("DATABASE_DSN", "file:data.db?cache=shared&_journal_mode=WAL"),
		SessionKey:  getEnv("SESSION_KEY", "apigateway-manager-secret-key-2024"),
		AppName:     getEnv("APP_NAME", "API网关管理平台"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}