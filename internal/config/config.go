package config

import "os"

type Config struct {
    Port        string
    Environment string
}

func LoadConfig() *Config {
    port := os.Getenv("APP_PORT")
    if port == "" {
        port = "8080"
    }

    environment := os.Getenv("APP_ENV")
    if environment == "" {
        environment = "development"
    }

    return &Config{
        Port:        port,
        Environment: environment,
    }
}