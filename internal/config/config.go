package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration.
type Config struct {
	ListenPort          string
	MaxConcurrency      int
	MaxSessions         int
	DefaultTimeout      time.Duration
	MaxResponseBytes    int64
	IdleConnTimeout     time.Duration
	TLSHandshakeTimeout time.Duration
}

// LoadFromEnv loads configuration from environment variables or usage defaults.
func LoadFromEnv() *Config {
	return &Config{
		ListenPort:          getEnv("LISTEN_PORT", ":8080"),
		MaxConcurrency:      getEnvInt("MAX_CONCURRENCY", 100),
		MaxSessions:         getEnvInt("MAX_SESSION", 10000), // Default high to cache many domains
		DefaultTimeout:      getEnvDuration("DEFAULT_TIMEOUT_MS", 30000) * time.Millisecond,
		MaxResponseBytes:    getEnvInt64("MAX_RESPONSE_BYTES", 10*1024*1024), // 10MB default
		IdleConnTimeout:     getEnvDuration("IDLE_CONN_TIMEOUT", 90*time.Second),
		TLSHandshakeTimeout: getEnvDuration("TLS_HANDSHAKE_TIMEOUT", 10*time.Second),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvInt64(key string, defaultVal int64) int64 {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.ParseInt(val, 10, 64); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return time.Duration(i)
		}
	}
	return defaultVal
}
