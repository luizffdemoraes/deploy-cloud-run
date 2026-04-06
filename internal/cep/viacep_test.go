package cep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Resolve_OK(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/01310100/json/" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"localidade":"São Paulo","uf":"SP"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	loc, err := c.Resolve(context.Background(), "01310100")
	if err != nil {
		t.Fatal(err)
	}
	if loc.City != "São Paulo" || loc.UF != "SP" {
		t.Fatalf("%+v", loc)
	}
}

func TestClient_Resolve_NotFound(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"erro":true}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.Resolve(context.Background(), "00000000")
	if err != ErrZipcodeNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestClient_Resolve_NotFoundStringTrue(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"erro":"true"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.Resolve(context.Background(), "00000000")
	if err != ErrZipcodeNotFound {
		t.Fatalf("got %v", err)
	}
}
