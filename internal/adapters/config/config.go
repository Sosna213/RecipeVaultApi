package config

import (
	"fmt"
	"os"
)

type Config struct {
	MongoURI     string
	DatabaseName string
	Port         string
}

func Load() *Config {
	uri := getEnv("MONGO_URI", "")
	fmt.Println(uri)
	return &Config{
		MongoURI:     uri,
		DatabaseName: getEnv("DB_NAME", "recipevault"),
		Port:         getEnv("PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
