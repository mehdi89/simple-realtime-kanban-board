// Package config loads server configuration from the environment. There are no
// globals: Load() returns a Config that is passed by value through constructors
// (AGENTS.md §2).
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string

	JWTSecret string
	JWTTTL    time.Duration

	AllowedOrigins []string

	// Signup gating (Phase 6). Empty allowlists mean "no restriction".
	AllowSignup         bool
	AllowedEmails       []string
	AllowedEmailDomains []string

	// Realtime (Phase 4). Empty RedisURL => in-process hub (single node).
	RedisURL          string
	RealtimeRelayMode string

	LogFormat string
}

func Load() (Config, error) {
	c := Config{
		Port:                getenv("PORT", "8088"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		AllowedOrigins:      splitCSV(getenv("ALLOWED_ORIGINS", "http://localhost:3001")),
		AllowSignup:         getbool("ALLOW_SIGNUP", true),
		AllowedEmails:       splitCSV(os.Getenv("ALLOWED_EMAILS")),
		AllowedEmailDomains: splitCSV(os.Getenv("ALLOWED_EMAIL_DOMAINS")),
		RedisURL:            os.Getenv("REDIS_URL"),
		RealtimeRelayMode:   getenv("REALTIME_RELAY_MODE", "legacy"),
		LogFormat:           os.Getenv("LOG_FORMAT"),
	}

	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return c, fmt.Errorf("JWT_SECRET is required")
	}

	ttl, err := time.ParseDuration(getenv("JWT_TTL", "720h"))
	if err != nil {
		return c, fmt.Errorf("invalid JWT_TTL: %w", err)
	}
	c.JWTTTL = ttl

	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getbool(key string, def bool) bool {
	switch strings.ToLower(os.Getenv(key)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

// splitCSV splits a comma-separated env value, trimming spaces and dropping empties.
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
