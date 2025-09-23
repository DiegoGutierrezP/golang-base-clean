package gateways

import (
	"encoding/json"
	"fmt"
	"io"
	"msa-auth-mfa/internal/application/models/dtos"
	"net/http"
	"net/url"
	"time"
)

type CalimacoGateway struct {
	client     *http.Client
	authApiUrl string
	apiUrl     string
}

func NewCalimacoGateway(apiUrl string, authApiUrl string) *CalimacoGateway {
	return &CalimacoGateway{
		client:     &http.Client{Timeout: 30 * time.Second}, // timeout recomendado
		authApiUrl: authApiUrl,
		apiUrl:     apiUrl,
	}
}

func (s *CalimacoGateway) Login(alias string, password string, captcha string, company string) (*dtos.CalimacoLoginResponse, error) {
	data := url.Values{}
	data.Set("alias", alias)
	data.Set("password", password)
	data.Set("captcha", captcha)
	data.Set("company", company)

	resp, err := s.client.PostForm(s.authApiUrl, data)

	if err != nil {
		return nil, fmt.Errorf("error en request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	fmt.Println(string(body))
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta: %w", err)
	}

	var loginResp dtos.CalimacoLoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	// if loginResp.Result != "OK" {
	// 	return nil, fmt.Errorf("API Error: %s", loginResp.Description)
	// }

	return &loginResp, nil

}

func (s *CalimacoGateway) GetUserDetails(session string, company string) (*dtos.CalimacoUserDetailResponse, error) {
	data := url.Values{}
	data.Set("session", session)
	data.Set("company", company)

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

	var apiResp dtos.CalimacoUserDetailResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	// if apiResp.Result != "OK" {
	// 	desc := ""
	// 	if apiResp.Description != nil {
	// 		desc = *apiResp.Description
	// 	}
	// 	return nil, fmt.Errorf("API Error: %s", desc)
	// }

	return &apiResp, nil
}
