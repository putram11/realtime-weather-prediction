package main

import (
	"os"
	"strconv"
	"time"
)

// Config holds application configuration
type Config struct {
	OpenWeatherAPIKey        string
	ServerPort               string
	ServerHost               string
	WeatherUpdateInterval    time.Duration
	PredictionUpdateInterval time.Duration
	LogLevel                 string
	LogFormat                string
	WeatherProvider          string
	MaxConcurrentRequests    int
	RequestTimeout           time.Duration
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	config := &Config{
		OpenWeatherAPIKey:        getEnv("OPENWEATHER_API_KEY", ""),
		ServerPort:               getEnv("SERVER_PORT", "8080"),
		ServerHost:               getEnv("SERVER_HOST", "localhost"),
		WeatherUpdateInterval:    getDurationEnv("WEATHER_UPDATE_INTERVAL", 2*time.Minute),
		PredictionUpdateInterval: getDurationEnv("PREDICTION_UPDATE_INTERVAL", 5*time.Minute),
		LogLevel:                 getEnv("LOG_LEVEL", "info"),
		LogFormat:                getEnv("LOG_FORMAT", "json"),
		WeatherProvider:          getEnv("WEATHER_PROVIDER", "mock"),
		MaxConcurrentRequests:    getIntEnv("MAX_CONCURRENT_REQUESTS", 10),
		RequestTimeout:           getDurationEnv("REQUEST_TIMEOUT", 10*time.Second),
	}

	return config
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getIntEnv gets integer environment variable with default value
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getDurationEnv gets duration environment variable with default value
func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
		// Try parsing as minutes
		if minutes, err := strconv.Atoi(value); err == nil {
			return time.Duration(minutes) * time.Minute
		}
	}
	return defaultValue
}
