package integration

import "os"

type Config struct {
	DatabaseURL string
	RedisAddr   string
}

func LoadConfig() Config {

	return Config{
		DatabaseURL: getEnv(
			"TEST_DATABASE_URL",
			"postgres://postgres:postgres@localhost:5433/opsguardian?sslmode=disable",
		),

		RedisAddr: getEnv(
			"TEST_REDIS_ADDR",
			"localhost:6380",
		),
	}
}

func getEnv(
	key string,
	defaultValue string,
) string {

	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}
