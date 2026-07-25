package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseDSN string
}

func Load() (Config, error) {
	loadEnvFiles()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		host := envOrDefault("MYSQL_HOST", "localhost")
		port := envOrDefault("MYSQL_PORT", "3306")
		user := os.Getenv("MYSQL_USER")
		password := os.Getenv("MYSQL_PASSWORD")
		database := os.Getenv("MYSQL_DATABASE")

		if user == "" || password == "" || database == "" {
			return Config{}, fmt.Errorf("set DATABASE_DSN or MYSQL_USER, MYSQL_PASSWORD, and MYSQL_DATABASE")
		}

		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, database)
	}

	return Config{
		Port:        port,
		DatabaseDSN: dsn,
	}, nil
}

func loadEnvFiles() {
	_ = godotenv.Load(
		".env",
		"../../.env",
	)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
