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
	iat := time.Now().UTC()
	exp := iat.Add(s.mfaTokenTTL)

	claims := jwt.MapClaims{
		"sub":         payload.UserId,
		"userId":      payload.UserId,
		"calimacoId":  payload.CalimacoId,
		"challengeId": payload.ChallengeId,
		"exp":         exp.Unix(),
		"iat":         iat.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.mfaTokenSecret)
	if err != nil {
		return "", appErrors.NewInternalException("no se pudo generar el token MFA", "", err)
	}

	return tokenString, nil
}

func (s *TokenSignerService) ValidateMfaToken(tokenString string) (*dtos.MfaTokenPayload, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("firma inválida en el token MFA", "", nil)
		}
		return s.mfaTokenSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("el token MFA ha expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("fallo al validar el token MFA", "", nil)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, appErrors.NewInternalException("os datos del token MFA no son válidos", "", nil)
	}

	return &dtos.MfaTokenPayload{
		UserId:      int64(claims["userId"].(float64)),
		CalimacoId:  int64(claims["calimacoId"].(float64)),
		ChallengeId: claims["challengeId"].(string),
	}, nil
}

func (s *TokenSignerService) GenerateAccessToken(payload dtos.AuthTokenPayload) (string, error) {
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

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.accessTokenSecret)
	if err != nil {
		return "", appErrors.NewInternalException("no se pudo generar el accessToken", "", err)
	}

	return tokenString, nil
}

func (s *TokenSignerService) ValidateAccessToken(tokenString string) (*dtos.AuthTokenPayload, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("firma inválida del accessToken", "", nil)
		}
		return s.accessTokenSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("el accessToken ha expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("fallo al validar el accessToken", "", nil)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, appErrors.NewInternalException("los datos del accessToken no son válidos", "", nil)
	}

	return &dtos.AuthTokenPayload{
		UserId:     int64(claims["userId"].(float64)),
		CalimacoId: int64(claims["calimacoId"].(float64)),
		Email:      claims["email"].(string),
		Phone:      claims["phone"].(string),
	}, nil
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
		return "", appErrors.NewInternalException("no se pudo generar la session MFA", "", err)
	}
	return tokenString, nil
}

func (s *TokenSignerService) ValidateMfaSession(tokenString string) (*dtos.MfaSessionPayload, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewInternalException("firma inválida de la session MFA", "", nil)
		}
		return s.mfaSessionSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, appErrors.NewUnauthorizedException("la session ha expirado", "", nil)
		}
		return nil, appErrors.NewInternalException("fallo al validar la session", "", nil)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, appErrors.NewInternalException("los datos de la session no son válidos", "", nil)
	}

	return &dtos.MfaSessionPayload{
		UserId:     int64(claims["userId"].(float64)),
		CalimacoId: int64(claims["calimacoId"].(float64)),
		Email:      claims["email"].(string),
		Phone:      claims["phone"].(string),
	}, nil
}
