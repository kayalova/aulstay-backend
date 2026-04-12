package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	AdminAPIKey string
}

func Load() *Config {
	return &Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DatabaseURL"),
		AdminAPIKey: os.Getenv("AdminAPIKey"),
	}
}
