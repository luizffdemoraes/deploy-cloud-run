package main

import (
	"log"
	"net/http"

	"github.com/luizffdemoraes/deploy-cloud-run/internal/cep"
	"github.com/luizffdemoraes/deploy-cloud-run/internal/config"
	"github.com/luizffdemoraes/deploy-cloud-run/internal/httpapi"
	"github.com/luizffdemoraes/deploy-cloud-run/internal/weather"
)

func main() {
	cfg := config.Load()
	if cfg.WeatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY é obrigatória")
	}

	via := &cep.Client{}
	w := &weather.Client{APIKey: cfg.WeatherAPIKey}

	h := &httpapi.Handler{
		Locations: via,
		Provider:  w,
		Log:       log.Default(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /weather", h.Weather)
	health := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
	mux.HandleFunc("GET /healthz", health)
	// Alias: em alguns ambientes (ex.: URL pública do Cloud Run) o path /healthz pode ser tratado na borda; /health segue até o container.
	mux.HandleFunc("GET /health", health)

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Printf("escutando em %s (GET /weather?cep=)", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
