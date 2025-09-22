package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Calimaco response models
type CalimacoLoginUser struct {
	Alias           string  `json:"alias"`
	UserID          int     `json:"user"`
	Email           string  `json:"email"`
	Status          string  `json:"status"`
	Db              int     `json:"db"`
	Country         string  `json:"country"`
	LastLogin       string  `json:"lastLogin"`
	Company         string  `json:"company"`
	PromotionChoice string  `json:"promotion_choice"`
	NationalID      string  `json:"national_id"`
	IpLoginErrors   int     `json:"ip_login_errors"`
	Otp             *string `json:"otp"`         // null → puntero
	FacebookID      *string `json:"facebook_id"` // null → puntero
	GoogleID        *string `json:"google_id"`   // null → puntero
	ClientDevice    string  `json:"client_device"`
	Session         string  `json:"session"`
}

type CalimacoLoginResponse struct {
	Type        string            `json:"type"`
	Company     string            `json:"company"`
	Event       string            `json:"event"`
	Result      string            `json:"result"`
	Ip          string            `json:"ip"`
	Code        int               `json:"code"`
	Description string            `json:"description"`
	User        CalimacoLoginUser `json:"user"`
}

type CalimacoService struct {
	client     *http.Client
	authApiUrl string
}

func NewCalimacoService(authApiUrl string) *CalimacoService {
	return &CalimacoService{
		client:     &http.Client{Timeout: 30 * time.Second}, // timeout recomendado
		authApiUrl: authApiUrl,
	}
}

func (s *CalimacoService) Login(alias string, password string, captcha string, company string) (*CalimacoLoginResponse, error) {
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

	var loginResp CalimacoLoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	fmt.Println(loginResp.Type)
	fmt.Println(loginResp.Company)
	fmt.Println(loginResp.Result)
	fmt.Println(loginResp.Description)
	if loginResp.Result != "OK" {
		return nil, fmt.Errorf("API Error: %s", loginResp.Description)
	}

	return &loginResp, nil

}
