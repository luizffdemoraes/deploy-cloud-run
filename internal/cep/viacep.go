package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultViaCEPBase = "https://viacep.com.br"

// Client consulta o ViaCEP.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func (c *Client) base() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultViaCEPBase
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

type viaCEPResponse struct {
	Erro       any    `json:"erro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
}

// Resolve retorna cidade e UF para o CEP já validado (8 dígitos).
func (c *Client) Resolve(ctx context.Context, cep8 string) (Location, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", c.base(), cep8)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Location{}, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Location{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Location{}, fmt.Errorf("viacep: status %d", resp.StatusCode)
	}

	var v viaCEPResponse
	if err := json.Unmarshal(body, &v); err != nil {
		return Location{}, err
	}
	if isViaCEPNotFound(v.Erro) {
		return Location{}, ErrZipcodeNotFound
	}
	if strings.TrimSpace(v.Localidade) == "" {
		return Location{}, ErrZipcodeNotFound
	}
	return Location{City: strings.TrimSpace(v.Localidade), UF: strings.TrimSpace(v.UF)}, nil
}

// ViaCEP já retornou "erro" como boolean e como string "true".
func isViaCEPNotFound(errField any) bool {
	switch v := errField.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return false
	}
}
