package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/luizffdemoraes/deploy-cloud-run/internal/cep"
)

func TestClient_CurrentCelsius(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/current.json" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temp_c":21.5}}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL + "/v1", APIKey: "k", HTTP: srv.Client()}
	got, err := c.CurrentCelsius(context.Background(), cep.Location{City: "Curitiba", UF: "PR"})
	if err != nil {
		t.Fatal(err)
	}
	if got != 21.5 {
		t.Fatalf("got %v", got)
	}
}
