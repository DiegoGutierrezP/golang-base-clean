package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"msa-auth-mfa/internal/config"
	"net/http"
	"time"
)

// IntermaxService maneja la comunicación con el servicio externo de SMS (Intermax/iTexting).
type IntermaxService struct {
	client   *http.Client
	apiURL   string
	apiKey   string
	apiToken string
}

// NewIntermaxService inicializa el cliente HTTP con las credenciales necesarias.
func NewIntermaxService(cfg *config.Config) *IntermaxService {
	return &IntermaxService{
		client:   &http.Client{Timeout: 20 * time.Second},
		apiURL:   "https://api.itexting.com",
		apiKey:   cfg.Intermax.ApiKey,
		apiToken: cfg.Intermax.ApiToken,
	}
}

// smsRequest representa el payload que se envía al API de Intermax.
type smsRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
	Text struct {
		DataCoding int    `json:"data_coding"`
		Body       string `json:"body"`
	} `json:"text"`
}

// SendSms envía un mensaje SMS a través del servicio Intermax/iTexting.
func (s *IntermaxService) SendSms(to, message string) (any, error) {
	reqPayload := smsRequest{
		From: "mp",
		To:   "51" + to,
		Type: "0",
	}
	reqPayload.Text.DataCoding = 0
	reqPayload.Text.Body = message

	payloadBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("error serializando payload SMS: %w", err)
	}

	url := fmt.Sprintf("%s/%s/sms", s.apiURL, s.apiKey)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("error creando request HTTP: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiToken)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error enviando SMS: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta del servicio SMS: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("error del servicio SMS (HTTP %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result = make(map[string]any)
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("error parseando respuesta del servicio SMS: %w", err)
	}

	return &result, nil
}
