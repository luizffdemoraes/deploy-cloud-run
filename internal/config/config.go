package config

import (
	"os"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Config carrega variáveis de ambiente necessárias ao servidor.
type Config struct {
	Port          string
	WeatherAPIKey string
}

// Load lê PORT (padrão 8080, como no Cloud Run) e WEATHER_API_KEY.
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
	}
}
