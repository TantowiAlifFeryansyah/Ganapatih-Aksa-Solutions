package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        string
	BaseURL        string
	Env            string
	DatabaseURL    string
	IPHashSalt     string
	AllowedOrigins string
}

func Load() *Config {
	_ = godotenv.Load()
	cfg := &Config{
		AppPort:        get("APP_PORT", "8080"),
		BaseURL:        get("BASE_URL", "http://localhost:8080"),
		Env:            get("ENV", "local"),
		DatabaseURL:    must("DATABASE_URL"),
		IPHashSalt:     get("IP_HASH_SALT", "local-salt"),
		AllowedOrigins: get("ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:3001,http://localhost:3002,http://localhost:3003"),
	}
	return cfg
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func must(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing required env: %s", key)
	}
	return v
}
