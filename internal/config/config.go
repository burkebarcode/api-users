package config

import (
	"log"
	"os"
)

type Config struct {
	Addr string
	DatabaseURL string
	Env string
}

func Load() Config {
	cfg := Config{
		Addr: getEnv("ADDR", ":8080"),
		DatabaseURL: mustEnv("DATABASE_URL"),
		Env: getEnv("ENV", "dev"),
	}
	return cfg
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env var %s", k)
	}
	return v
}
