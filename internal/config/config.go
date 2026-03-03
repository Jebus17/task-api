package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Archivo .env no encontrado, usando variables de entorno")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Valor por defecto
	}

	return &Config{
		Port: ":" + port,
	}
}
