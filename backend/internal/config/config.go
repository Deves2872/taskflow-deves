package config

import "os"

type Config struct {
	DBURL     string
	JWTSecret string
}

func Load() *Config {
	return &Config{
		DBURL:     getEnv("DATABASE_URL", ""),
		JWTSecret: getEnv("JWT_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
