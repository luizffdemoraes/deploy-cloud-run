package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luizffdemoraes/deploy-cloud-run/internal/cep"
)

type stubLoc struct {
	loc cep.Location
	err error
}

func (s *stubLoc) Resolve(ctx context.Context, c string) (cep.Location, error) {
	return s.loc, s.err
}

type stubWeather struct {
	c   float64
	err error
}

func (s *stubWeather) CurrentCelsius(ctx context.Context, loc cep.Location) (float64, error) {
	return s.c, s.err
}

func TestWeather_Success(t *testing.T) {
	t.Parallel()
	h := &Handler{
		Locations: &stubLoc{loc: cep.Location{City: "São Paulo", UF: "SP"}},
		Provider:  &stubWeather{c: 28.5},
	}
	req := httptest.NewRequest(http.MethodGet, "/weather?cep=01310100", nil)
	rec := httptest.NewRecorder()
	h.Weather(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"temp_C":28.5`) || !strings.Contains(body, `"temp_F":83.3`) {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestWeather_InvalidZipcode(t *testing.T) {
	t.Parallel()
	h := &Handler{
		Locations: &stubLoc{},
		Provider:  &stubWeather{},
	}
	req := httptest.NewRequest(http.MethodGet, "/weather?cep=123", nil)
	rec := httptest.NewRecorder()
	h.Weather(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("code %d", rec.Code)
	}
	b, _ := io.ReadAll(rec.Body)
	if string(b) != "invalid zipcode" {
		t.Fatalf("body %q", b)
	}
}

func TestWeather_NotFound(t *testing.T) {
	t.Parallel()
	h := &Handler{
		Locations: &stubLoc{err: cep.ErrZipcodeNotFound},
		Provider:  &stubWeather{},
	}
	req := httptest.NewRequest(http.MethodGet, "/weather?cep=00000000", nil)
	rec := httptest.NewRecorder()
	h.Weather(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code %d", rec.Code)
	}
	b, _ := io.ReadAll(rec.Body)
	if string(b) != "can not find zipcode" {
		t.Fatalf("body %q", b)
	}
}

func TestWeather_UpstreamError(t *testing.T) {
	t.Parallel()
	h := &Handler{
		Locations: &stubLoc{err: errors.New("network")},
		Provider:  &stubWeather{},
	}
	req := httptest.NewRequest(http.MethodGet, "/weather?cep=01310100", nil)
	rec := httptest.NewRecorder()
	h.Weather(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("code %d", rec.Code)
	}
}
