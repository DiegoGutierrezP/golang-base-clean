package gateways

import (
	"encoding/json"
	"fmt"
	"io"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"net/http"
	"net/url"
	"time"
)

type CalimacoGateway struct {
	client  *http.Client
	apiUrl  string
	company string
}

func NewCalimacoGateway(config *config.Config) *CalimacoGateway {
	return &CalimacoGateway{
		client:  &http.Client{Timeout: 30 * time.Second}, // timeout recomendado
		apiUrl:  config.Calimaco.ApiUrl,
		company: config.Calimaco.Company,
	}
}

func (s *CalimacoGateway) Login(alias string, password string, captcha string) (*dtos.CalimacoResponse, error) {
	data := url.Values{}
	data.Set("alias", alias)
	data.Set("password", password)
	data.Set("captcha", captcha)
	data.Set("company", s.company)

	url := fmt.Sprintf("%s%s", s.apiUrl, "/auth/login")

	resp, err := s.client.PostForm(url, data)

	if err != nil {
		return nil, fmt.Errorf("error en request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta: %w", err)
	}

	// fmt.Print(string(body))

	var loginResp dtos.CalimacoResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	return &loginResp, nil
}

func (s *CalimacoGateway) GetUserDetails(session string) (*dtos.CalimacoResponse, error) {
	data := url.Values{}
	data.Set("session", session)
	data.Set("company", s.company)

	url := fmt.Sprintf("%s%s", s.apiUrl, "/data/getUserDetails")

	resp, err := s.client.PostForm(url, data)

	if err != nil {
		return nil, fmt.Errorf("error en request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta: %w", err)
	}

	// fmt.Print(string(body))

	var apiResp dtos.CalimacoResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	return &apiResp, nil
}

func (s *CalimacoGateway) ValidateSession(session string) (*dtos.CalimacoResponse, error) {
	data := url.Values{}
	data.Set("session", session)
	data.Set("company", s.company)

	url := fmt.Sprintf("%s%s", s.apiUrl, "/data/validateSession")

	resp, err := s.client.PostForm(url, data)

	if err != nil {
		return nil, fmt.Errorf("error en request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta: %w", err)
	}

	// fmt.Print(string(body))

	var apiResp dtos.CalimacoResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	return &apiResp, nil
}
