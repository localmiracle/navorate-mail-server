package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	SMTP      SMTPConfig
	WebSocket WebSocketConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type DatabaseConfig struct {
	Type string
	Path string
}

type SMTPConfig struct {
	Port     int
	Host     string
	Domain   string
	MainMail string
}

type WebSocketConfig struct {
	Port string
	Host string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			Type: getEnv("DB_TYPE", "sqlite"),
			Path: getEnv("DB_PATH", "./mail.db"),
		},
		SMTP: SMTPConfig{
			Port:     getEnvAsInt("SMTP_PORT", 25),
			Host:     getEnv("SMTP_HOST", "0.0.0.0"),
			Domain:   getEnv("SMTP_DOMAIN", "navorate.com"),
			MainMail: getEnv("MAIN_MAIL", "main@navorate.com"),
		},
		WebSocket: WebSocketConfig{
			Port: getEnv("WS_PORT", "8081"),
			Host: getEnv("WS_HOST", "0.0.0.0"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
