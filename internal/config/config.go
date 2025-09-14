package config

import "os"

type Config struct {
	DBPath string
	Port   string
}

func Load() *Config {
	return &Config{
		DBPath: getEnv("DB_PATH", "./data/todo.db"),
		Port:   getEnv("PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}