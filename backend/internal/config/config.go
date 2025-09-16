package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL   string
	JWTSecret     string
	UploadPath    string
	MaxUploadSize int64
	RateLimitRPS  int
}

func Load() *Config {
	maxSize, _ := strconv.ParseInt(getEnv("MAX_UPLOAD_SIZE", "10485760"), 10, 64)
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_RPS", "2"))

	return &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://filevault:filevault123@localhost:5432/filevault?sslmode=disable"),
		JWTSecret:     getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		UploadPath:    getEnv("UPLOAD_PATH", "./uploads"),
		MaxUploadSize: maxSize,
		RateLimitRPS:  rateLimit,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
