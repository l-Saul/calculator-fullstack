// Package config reads the service settings from environment variables.
package config

import "os"

// Config holds the runtime settings of the API. StaticDir is empty in
// local development, where Vite serves the frontend, and set in the Docker
// image, where the API serves it.
type Config struct {
	Port      string
	StaticDir string
}

// Load reads PORT and STATIC_DIR, using port 7341 when PORT is not set.
func Load() Config {
	return Config{
		Port:      getEnv("PORT", "7341"),
		StaticDir: os.Getenv("STATIC_DIR"),
	}
}

// Addr returns the listen address for http.Server, such as ":7341".
func (c Config) Addr() string {
	return ":" + c.Port
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
