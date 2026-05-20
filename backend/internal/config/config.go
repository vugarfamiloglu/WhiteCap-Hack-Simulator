package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DatabasePath      string
	JWTSecret         string
	JWTTTL            time.Duration
	AllowRegistration bool
	AllowedOrigins    []string
}

func Load() *Config {
	_ = godotenv.Load()
	cfg := &Config{
		Port:              env("PORT", "7000"),
		DatabasePath:      env("DATABASE_PATH", "./whitecap.db"),
		JWTSecret:         env("JWT_SECRET", "dev-only-secret-please-change-now-32chars-plus"),
		JWTTTL:            time.Duration(envInt("JWT_TTL_HOURS", 168)) * time.Hour,
		AllowRegistration: envBool("ALLOW_REGISTRATION", true),
		AllowedOrigins:    csv(env("ALLOWED_ORIGINS", "http://localhost:3000")),
	}
	if cfg.JWTSecret == "dev-only-secret-please-change-now-32chars-plus" {
		log.Println("[warn] using default JWT secret — set JWT_SECRET in .env for production")
	}
	return cfg
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
func envBool(k string, def bool) bool {
	if v := os.Getenv(k); v != "" {
		return strings.EqualFold(v, "true") || v == "1" || strings.EqualFold(v, "yes")
	}
	return def
}
func csv(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
