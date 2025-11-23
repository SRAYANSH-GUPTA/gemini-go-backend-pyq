package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	GeminiAPIKey   string
	Port           string
	AllowedOrigins string
	RateLimit      int
	RateWindow     int
	Environment    string
}

func LoadConfig() *Config {
	rateLimitStr := os.Getenv("RATE_LIMIT")
	rateLimit, err := strconv.Atoi(rateLimitStr)
	if err != nil || rateLimit == 0 {
		rateLimit = 10
	}

	rateWindowStr := os.Getenv("RATE_WINDOW")
	rateWindow, err := strconv.Atoi(rateWindowStr)
	if err != nil || rateWindow == 0 {
		rateWindow = 60
	}

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}

	return &Config{
		GeminiAPIKey:   os.Getenv("GEMINI_API_KEY"),
		Port:           getEnv("PORT", "8080"),
		AllowedOrigins: allowedOrigins,
		RateLimit:      rateLimit,
		RateWindow:     rateWindow,
		Environment:    getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func (c *Config) IsProduction() bool {
	return strings.ToLower(c.Environment) == "production"
}
