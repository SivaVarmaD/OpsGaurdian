package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string

	DatabaseURL string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	Environment string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),

		DatabaseURL: getEnv(
			"DATABASE_URL",
			"postgres://postgres:postgres@localhost:5432/opsguardian?sslmode=disable",
		),

		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnv("REDIS_PORT", "6379"),

		RedisPassword: getEnv("REDIS_PASSWORD", ""),

		Environment: getEnv("ENVIRONMENT", "development"),
	}

	log.Println("Configuration loaded")

	return cfg
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}