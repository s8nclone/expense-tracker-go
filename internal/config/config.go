package config

import (
	"os"
	"strings"
)

const (
	DefaultPort   = "8080"
	DefaultDBPath = "./expenses.db"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port   string
	DBPath string
}

// Load reads configuration from environment variables, falling back to defaults
// when a variable is unset or empty.
func Load() Config {
	return Config{
		Port:   envOrDefault("PORT", DefaultPort),
		DBPath: envOrDefault("DB_PATH", DefaultDBPath),
	}
}

// Addr returns the TCP listen address formatted for net/http.Server.
func (c Config) Addr() string {
	return ":" + c.Port
}

func envOrDefault(key, fallback string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}
