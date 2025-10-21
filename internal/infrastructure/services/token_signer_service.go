package services

import (
	"encoding/json"
	"errors"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/pkg/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenSignerService struct {
	accessTokenSecret []byte
	accessTokenTTL    time.Duration
	mfaTokenSecret    []byte
	mfaTokenTTL       time.Duration
	idTokenSecret     []byte
	idTokenTTL        time.Duration
}

func NewTokenSignerService(
	config *config.Config,
) *TokenSignerService {

	return &TokenSignerService{
		accessTokenSecret: []byte(config.Mfa.AccessTokenSecret),
		accessTokenTTL:    time.Duration(config.Mfa.AccessTokenTTLMinutes) * time.Minute,
		mfaTokenSecret:    []byte(config.Mfa.MfaTokenSecret),
		mfaTokenTTL:       time.Duration(config.Mfa.MfaTokenTTLMinutes) * time.Minute,
		idTokenSecret:     []byte(config.Mfa.IdTokenSecret),
		idTokenTTL:        time.Duration(config.Mfa.IdTokenTTLMinutes) * time.Minute,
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

func (s *TokenSignerService) GenerateAccessToken(payload dtos.AuthAccessTokenPayload) (string, error) {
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

func (s *TokenSignerService) ValidateAccessToken(tokenString string) (*dtos.AuthAccessTokenPayload, error) {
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

	return &dtos.AuthAccessTokenPayload{
		UserId:     int64(claims["userId"].(float64)),
		CalimacoId: int64(claims["calimacoId"].(float64)),
		Email:      claims["email"].(string),
		Phone:      claims["phone"].(string),
	}, nil
}

func (s *TokenSignerService) GenerateIdToken(payload dtos.AuthIdTokenPayload) (string, error) {
	iat := time.Now().UTC()
	exp := iat.Add(s.idTokenTTL)

	// remove session for security
	payload.CalimacoUser.Session = ""

	// Convertimos la estructura a un map
	userMap, err := utils.StructToMapJSON(payload.CalimacoUser)

	if err != nil {
		return "", appErrors.NewInternalException("no se pudo generar el ID Token", "", err)
	}

	// Creamos los claims con la propiedad "calimacoUser"
	claims := jwt.MapClaims{
		// "iss":          "https://your-auth-server.com",
		// "aud":          "your-client-id",
		"sub":          payload.UserId,
		"exp":          exp.Unix(),
		"iat":          iat.Unix(),
		"calimacoUser": userMap,
	}

	// Creamos y firmamos el token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.idTokenSecret)
	if err != nil {
		return "", appErrors.NewInternalException("no se pudo generar el ID Token", "", err)
	}

	return tokenString, nil
}

func (s *TokenSignerService) ValidateIdToken(tokenString string) (*dtos.AuthIdTokenPayload, error) {
	// Parseamos y validamos el token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validamos que el método de firma sea HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
		}
		return s.idTokenSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, appErrors.NewUnauthorizedException("token inválido o expirado", "", err)
	}

	// Extraemos los claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, appErrors.NewInternalException("no se pudieron leer los claims del token", "", nil)
	}

	// Extraer userId desde "sub"
	userIdFloat, ok := claims["sub"].(float64)
	if !ok {
		return nil, appErrors.NewInternalException("el token no contiene un sub válido", "", nil)
	}
	userId := int64(userIdFloat)

	// Extraemos el objeto calimacoUser
	userDataRaw, ok := claims["calimacoUser"]
	if !ok {
		return nil, appErrors.NewInternalException("el token no contiene datos de usuario", "", nil)
	}

	// Convertimos el objeto a JSON y luego a la estructura
	userDataBytes, err := json.Marshal(userDataRaw)
	if err != nil {
		return nil, appErrors.NewInternalException("error al serializar datos de usuario", "", err)
	}

	var user dtos.CalimacoUser
	err = json.Unmarshal(userDataBytes, &user)
	if err != nil {
		return nil, appErrors.NewInternalException("error al deserializar datos de usuario", "", err)
	}

	return &dtos.AuthIdTokenPayload{
		UserId:       userId,
		CalimacoUser: user,
	}, nil
}
