package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/luizffdemoraes/deploy-cloud-run/internal/cep"
	"github.com/luizffdemoraes/deploy-cloud-run/internal/temperature"
)

// LocationResolver resolve CEP (8 dígitos) em localização.
type LocationResolver interface {
	Resolve(ctx context.Context, cep string) (cep.Location, error)
}

// WeatherProvider retorna temperatura atual em °C.
type WeatherProvider interface {
	CurrentCelsius(ctx context.Context, loc cep.Location) (float64, error)
}

// Handler expõe GET /weather?cep=...
type Handler struct {
	Locations LocationResolver
	Provider  WeatherProvider
	Log       *log.Logger
}

type weatherJSON struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

// Weather trata GET /weather?cep=...
func (h *Handler) Weather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	raw := r.URL.Query().Get("cep")
	digits, err := cep.ValidateRaw(raw)
	if err != nil {
		writePlain(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}

	ctx := r.Context()
	loc, err := h.Locations.Resolve(ctx, digits)
	if err != nil {
		if errors.Is(err, cep.ErrZipcodeNotFound) {
			writePlain(w, http.StatusNotFound, "can not find zipcode")
			return
		}
		h.logf("resolve cep: %v", err)
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	tempC, err := h.Provider.CurrentCelsius(ctx, loc)
	if err != nil {
		h.logf("weather: %v", err)
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	f, k := temperature.FromCelsius(tempC)
	tc, tf, tk := temperature.RoundDisplay(tempC, f, k)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(weatherJSON{TempC: tc, TempF: tf, TempK: tk}); err != nil {
		h.logf("encode json: %v", err)
	}
}

func writePlain(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(msg))
}

func (h *Handler) logf(format string, v ...any) {
	if h.Log != nil {
		h.Log.Printf(format, v...)
	}
}
