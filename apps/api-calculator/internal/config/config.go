// Package config reads the service settings from environment variables.
package config

import "os"

// Config holds the settings the API reads from the environment.
type Config struct {
	Port string
}

// Load reads PORT, using 7341 when it is not set.
func Load() Config {
	return Config{Port: getEnv("PORT", "7341")}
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
