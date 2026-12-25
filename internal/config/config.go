package config

import "os"

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	RedisAddr   string
}

func Load() Config {
	return Config{
		HTTPAddr:    get("HTTP_ADDR", ":8080"),
		DatabaseURL: get("DATABASE_URL", "postgres://pulsewatch:pulsewatch@localhost:5432/pulsewatch?sslmode=disable"),
		RedisAddr:   get("REDIS_ADDR", "localhost:6379"),
	}
}

func get(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
