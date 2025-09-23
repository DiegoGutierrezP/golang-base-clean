package auth

import (
	"encoding/base64"
	"encoding/json"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type AuthLoginUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
	redisService    *cache.RedisCache
}

func NewAuthLoginUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, redisService *cache.RedisCache) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		redisService:    redisService,
	}
}

func (uc *AuthLoginUseCase) Execute(rq *requests.AuthLoginRequest) (any, error) {

	company := "ATP"
	resp, err := uc.calimacoGateway.Login(rq.Alias, rq.Password, rq.Captcha, company)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al llamar la api calimaco ", err.Error())
	}

	calimacoUser := resp.User

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", err.Error())
	}

	requireTwoFAA := user != nil && user.TwoFAActive

	if user == nil {
		now := time.Now().UTC()

		secretKey, err := utils.GenerateKey(32)
		if err != nil {
			return nil, appErrors.NewInternalException("Error al generar el secreto", err.Error())
		}

		user = &entities.User{
			CalimacoID:  int64(calimacoUser.UserID),
			Alias:       calimacoUser.Alias,
			TwoFAActive: false,
			TwoFAMethod: "sms",
			TwoFASecret: utils.KeyAsBase64(secretKey),
			LastLoginAt: &now,
		}

		if err := uc.userRepository.Create(user); err != nil {
			return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", err.Error())
		}

		requireTwoFAA = true
	}

	var loginToken *string
	if requireTwoFAA {
		loginToken, err = uc.generateLoginToken(user, calimacoUser, rq.Password)

		if err != nil {
			return nil, err
		}
	}

	result := make(map[string]any)

	result["user_id"] = user.ID
	if requireTwoFAA {
		result["login_token"] = loginToken
	} else {
		result["user"] = calimacoUser
	}

	return result, nil
}

func (uc *AuthLoginUseCase) generateLoginToken(user *entities.User, calimacoUser dtos.CalimacoLoginUser, password string) (*string, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(user.TwoFASecret)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al decodificar el secreto", err.Error())
	}

	iat := time.Now().UTC()

	payload := dtos.AuthLoginTokenPayload{
		UserId:     int(user.ID),
		CalimacoId: calimacoUser.UserID,
		Alias:      calimacoUser.Alias,
		Email:      calimacoUser.Email,
		Password:   password,
		Iat:        iat,
		Exp:        iat.Add(15 * time.Minute),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al serializar payload de login", err.Error())
	}

	loginToken, err := utils.EncryptAESGCM(data, keyBytes)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al generar token de login", err.Error())
	}

	return &loginToken, nil
}
