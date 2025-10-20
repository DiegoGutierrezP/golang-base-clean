package services

import (
	"errors"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenSignerService struct {
	accessTokenSecret []byte
	accessTokenTTL    time.Duration
	mfaTokenSecret    []byte
	mfaTokenTTL       time.Duration
	mfaSessionSecret  []byte
	mfaSessionTTL     time.Duration
}

func NewTokenSignerService(
	config *config.Config,
) *TokenSignerService {

	return &TokenSignerService{
		accessTokenSecret: []byte(config.Mfa.AccessTokenSecret),
		accessTokenTTL:    time.Duration(config.Mfa.AccessTokenTTLMinutes) * time.Minute,
		mfaTokenSecret:    []byte(config.Mfa.MfaTokenSecret),
		mfaTokenTTL:       time.Duration(config.Mfa.MfaTokenTTLMinutes) * time.Minute,
		mfaSessionSecret:  []byte(config.Mfa.MfaSessionSecret),
		mfaSessionTTL:     time.Duration(config.Mfa.MfaSessionTTLMinutes) * time.Minute,
	}
}

func (s *TokenSignerService) GenerateMfaToken(payload dtos.MfaTokenPayload) (string, error) {
	// Set the expiration time
	iat := time.Now().UTC()
	exp := iat.Add(s.mfaTokenTTL)

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":         payload.UserId,      // subject (user ID)
		"userId":      payload.UserId,      // custom claim
		"calimacoId":  payload.CalimacoId,  // custom claim
		"challengeId": payload.ChallengeId, // custom claim
		"exp":         exp.Unix(),          // expiration time
		"iat":         iat.Unix(),          // issued at time
	}
	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with our secret key
	tokenString, err := token.SignedString(s.mfaTokenSecret)
	if err != nil {
		return "", appErrors.NewInternalException("Error al generar el token ", "", err)
	}
	return tokenString, nil
}

func (s *TokenSignerService) ValidateMfaToken(tokenString string) (*dtos.MfaTokenPayload, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("Token inválido", "", nil)
		}
		return s.mfaTokenSecret, nil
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
			UserId:      int64(claims["userId"].(float64)),
			CalimacoId:  int64(claims["calimacoId"].(float64)),
			ChallengeId: claims["challengeId"].(string),
		}, nil
	}
	return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", "", nil)
}

func (s *TokenSignerService) GenerateAccessToken(payload dtos.AuthTokenPayload) (string, error) {
	// Set the expiration time
	iat := time.Now().UTC()
	exp := iat.Add(s.accessTokenTTL)

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":        payload.UserId,     // subject (user ID)
		"userId":     payload.UserId,     // custom claim
		"calimacoId": payload.CalimacoId, // custom claim
		"email":      payload.Email,      // custom claim
		"phone":      payload.Phone,      // custom claim
		"exp":        exp.Unix(),         // expiration time
		"iat":        iat.Unix(),         // issued at time
	}
	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with our secret key
	tokenString, err := token.SignedString(s.accessTokenSecret)
	if err != nil {
		return "", appErrors.NewInternalException("Error al generar el token de acceso ", "", err)
	}
	return tokenString, nil
}

func (s *TokenSignerService) ValidateAccessToken(tokenString string) (*dtos.AuthTokenPayload, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("Token inválido", "", nil)
		}
		return s.accessTokenSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("Token expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("Token inválido", "", nil)
	}
	// Extract and validate claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &dtos.AuthTokenPayload{
			UserId:     int64(claims["userId"].(float64)),
			CalimacoId: int64(claims["calimacoId"].(float64)),
			Email:      claims["email"].(string),
			Phone:      claims["phone"].(string),
		}, nil
	}
	return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", "", nil)
}

func (s *TokenSignerService) GenerateMfaSession(payload dtos.MfaSessionPayload) (string, error) {
	// Set the expiration time
	iat := time.Now().UTC()
	exp := iat.Add(s.mfaSessionTTL)

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":        payload.UserId,     // subject (user ID)
		"userId":     payload.UserId,     // custom claim
		"calimacoId": payload.CalimacoId, // custom claim
		"email":      payload.Email,      // custom claim
		"phone":      payload.Phone,      // custom claim
		"exp":        exp.Unix(),         // expiration time
		"iat":        iat.Unix(),         // issued at time
	}
	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with our secret key
	tokenString, err := token.SignedString(s.mfaSessionSecret)
	if err != nil {
		return "", appErrors.NewInternalException("Error al generar el token de acceso ", "", err)
	}
	return tokenString, nil
}

func (s *TokenSignerService) ValidateMfaSession(tokenString string) (*dtos.MfaSessionPayload, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("Token inválido", "", nil)
		}
		return s.mfaSessionSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("Token expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("Token inválido", "", nil)
	}
	// Extract and validate claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &dtos.MfaSessionPayload{
			UserId:     int64(claims["userId"].(float64)),
			CalimacoId: int64(claims["calimacoId"].(float64)),
			Email:      claims["email"].(string),
			Phone:      claims["phone"].(string),
		}, nil
	}
	return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", "", nil)
}
