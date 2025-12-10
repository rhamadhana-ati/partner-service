package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	// App
	AppVersion string

	// Server
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	// MongoDB
	MongoURI      string
	MongoDB       string
	MongoUser     string
	MongoPassword string

	// Auth
	AuthUser     string
	AuthPassword string
	JWTSecret    string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	// Set defaults and override with env vars
	config := &Config{
		AppVersion:   getEnv("APP_VERSION", "1.0.0"),
		Port:         getEnv("APP_PORT", "8080"), // Changed to match your .env
		ReadTimeout:  time.Duration(getEnvAsInt("READ_TIMEOUT", 30)) * time.Second,
		WriteTimeout: time.Duration(getEnvAsInt("WRITE_TIMEOUT", 30)) * time.Second,

		MongoURI:      getEnv("MONGODB_DSN", "mongodb+srv://doadmin:2O3S14QeBP6x950Y@daisi-db-mongodb-sgp1-dev-18fbb9d5.mongo.ondigitalocean.com/daisi?tls=true&authSource=admin&replicaSet=daisi-db-mongodb-sgp1-dev"),
		MongoDB:       getEnv("MONGO_DB", "daisi"),
		MongoUser:     getEnv("MONGO_USER", "doadmin"),
		MongoPassword: getEnv("MONGO_PASSWORD", "2O3S14QeBP6x950Y"),

		AuthUser:     getEnv("AUTH_USER", "atiuser"),
		AuthPassword: getEnv("AUTH_PASSWORD", "ati1234"),
		JWTSecret:    getEnv("JWT_SECRET", "secret-key"),
	}

	return config, nil
}

// Helper functions to get environment variables
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
