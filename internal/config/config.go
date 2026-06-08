package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	cfg := &Config{
		AppPort:    os.Getenv("APP_PORT"),
		DBHost:     os.Getenv("DB_HOST"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}

	log.Printf("App Port: %s", cfg.AppPort)
	log.Printf("Database Host: %s", cfg.DBHost)
	log.Printf("Database User: %s", cfg.DBUser)
	log.Printf("Database Password: %s", cfg.DBPassword)
	log.Printf("Database Name: %s", cfg.DBName)

	return cfg

}
