package services

import (
	"encoding/json"
	"errors"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/pkg/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type MfaService struct {
	redisService    *cache.RedisCache
	intermaxService *IntermaxService
	mailService     *MailService
	jwtSecret       []byte
	accessTokenTTL  time.Duration
	otpTtl          time.Duration
}

func NewMfaService(
	redisService *cache.RedisCache,
	intermaxService *IntermaxService,
	mailService *MailService,
	config *config.Config,
) *MfaService {

	return &MfaService{
		redisService:    redisService,
		intermaxService: intermaxService,
		mailService:     mailService,
		jwtSecret:       []byte(config.Mfa.JwtSecret),
		accessTokenTTL:  time.Duration(config.Mfa.AccessTokenTTLMinutes) * time.Minute,
		otpTtl:          time.Duration(config.Mfa.OtpTtlSeconds) * time.Second,
	}
}

func (s *MfaService) SetChallenge(challengeId string, payload dtos.MfaChallengePayload) (time.Duration, error) {
	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	key := utils.ChallengeRedisKey(challengeId)

	if err := s.redisService.Set(key, string(dataBytes), s.otpTtl); err != nil {
		return 0, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}
	return s.otpTtl, nil
}

func (s *MfaService) GetChallenge(challengeId string) (*dtos.MfaChallengePayload, error) {
	key := utils.ChallengeRedisKey(challengeId)

	redisValue, err := s.redisService.Get(key)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}

	var payload dtos.MfaChallengePayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid payload", "", err)
	}

	return &payload, nil
}

func (s *MfaService) DeleteChallenge(challengeId string) (*dtos.MfaChallengePayload, error) {
	key := utils.ChallengeRedisKey(challengeId)

	if err := s.redisService.Delete(key); err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}
	return nil, nil
}

func (s *MfaService) SendChallenge(method twofamethod.TwofaMethod, destination string, code string) error {
	switch method {
	case twofamethod.SMS:
		_, err := s.intermaxService.SendSms(destination, code)
		if err != nil {
			return err
		}
	case twofamethod.Email:
		subject := "Código de verificación"
		variables := map[string]string{
			"Code": code,
			"Name": "Usuario sobrino",
		}
		if err := s.mailService.SendMail([]string{destination}, subject, "otp_verification.html", variables, ""); err != nil {
			return err
		}
	default:
		return errors.New("método de envio inválido")
	}

	return nil
}

func (s *MfaService) GenerateToken(payload dtos.MfaTokenPayload) (string, error) {
	// Set the expiration time
	iat := time.Now().UTC()
	exp := iat.Add(s.accessTokenTTL)

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":             payload.UserId,          // subject (user ID)
		"userId":          payload.UserId,          // custom claim
		"calimacoId":      payload.CalimacoId,      // custom claim
		"calimacoSession": payload.CalimacoSession, // custom claim
		"challengeId":     payload.ChallengeId,     // custom claim
		"exp":             exp.Unix(),              // expiration time
		"iat":             iat.Unix(),              // issued at time
	}
	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with our secret key
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", appErrors.NewInternalException("Error al generar el token ", "", err)
	}
	return tokenString, nil
}

func (s *MfaService) ValidateToken(tokenString string) (*dtos.MfaTokenPayload, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("Token inválido", "", nil)
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("Token expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("Token inválido", "", nil)
	}
	// Extract and validate claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &dtos.MfaTokenPayload{
			UserId:          int64(claims["userId"].(float64)),
			CalimacoId:      int64(claims["calimacoId"].(float64)),
			CalimacoSession: claims["calimacoSession"].(string),
		}, nil
	}
	return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", "", nil)
}
