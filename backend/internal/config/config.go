package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port          string
	Host          string
	MongoURI      string
	MongoUser     string
	MongoPassword string
	DatabaseName  string
	WebDir        string
	CookieSecure  bool
}

func Load() (Config, error) {
	secure, err := strconv.ParseBool(getEnv("COOKIE_SECURE", "false"))

	if err != nil {
		return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
	}

	cfg := Config{
		Port:          getEnv("PORT", "8080"),
		Host:          getEnv("HOST", "127.0.0.1"),
		MongoURI:      os.Getenv("MONGO_URI"),
		MongoUser:     os.Getenv("MONGO_USER"),
		MongoPassword: os.Getenv("MONGO_PASSWORD"),
		DatabaseName:  getEnv("MONGO_DATABASE", "coursework"),
		WebDir:        getEnv("WEB_DIR", "./web"),
		CookieSecure:  secure,
	}

	if cfg.MongoURI == "" {
		return Config{}, fmt.Errorf("MONGO_URI is required")
	}

	if cfg.MongoUser == "" || cfg.MongoPassword == "" {
		return Config{}, fmt.Errorf("MongoDB credentials are required")
	}

	return cfg, nil
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}
