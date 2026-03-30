package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/luizffdemoraes/deploy-cloud-run/internal/cep"
)

const defaultBaseURL = "https://api.weatherapi.com/v1"

// Client consulta a WeatherAPI (current weather).
type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func (c *Client) base() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultBaseURL
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

type currentResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

// CurrentCelsius retorna a temperatura atual em °C para a localização.
func (c *Client) CurrentCelsius(ctx context.Context, loc cep.Location) (float64, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return 0, fmt.Errorf("weather: missing API key")
	}
	q := fmt.Sprintf("%s, %s, Brazil", loc.City, loc.UF)
	u, err := url.Parse(c.base() + "/current.json")
	if err != nil {
		return 0, err
	}
	qv := u.Query()
	qv.Set("key", c.APIKey)
	qv.Set("q", q)
	u.RawQuery = qv.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weatherapi: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var out currentResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, err
	}
	return out.Current.TempC, nil
}
