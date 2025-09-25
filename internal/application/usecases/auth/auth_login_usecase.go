package auth

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"

	"github.com/google/uuid"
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
		return nil, appErrors.NewBadRequestException("Error al llamar la api calimaco ", err)
	}

	if resp.Result != "OK" {
		if resp.Code == 2 {
			return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", nil)
		}
		return nil, appErrors.NewBadRequestException("Hubo un error en el login", nil)
	}

	calimacoUser := resp.User

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", err)
	}

	// if user exist in db,  the 2FA step depends on the value of the TwoFAActive column.
	requireTwoFAA := user != nil && user.TwoFAActive

	// if user doesnt exist in DB , register them
	if user == nil {
		user, err = uc.registerUser(calimacoUser)

		if err != nil {
			return nil, err
		}

		//if user is new in mfa, the 2FA step is required
		requireTwoFAA = true
	}

	// if the 2FA step is active, we must generate a challenge
	if requireTwoFAA {
		challengeId, err := uc.generateChallenge(user, calimacoUser)
		if err != nil {
			return nil, err
		}

		return challengeId, nil
	}

	//TODO: define format response
	return calimacoUser, nil
}

func (uc *AuthLoginUseCase) registerUser(calimacoUser dtos.CalimacoLoginUser) (*entities.User, error) {
	now := time.Now().UTC()

	// secretKey, err := utils.GenerateKey(32)
	secretKey := utils.GenerateClientSecret()

	user := &entities.User{
		CalimacoID:  int64(calimacoUser.UserID),
		Alias:       calimacoUser.Alias,
		TwoFAActive: false,
		TwoFAMethod: string(constants.TwofaMethodSMS),
		TwoFASecret: secretKey,
		LastLoginAt: &now,
	}

	if err := uc.userRepository.Create(user); err != nil {
		return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", err)
	}

	return user, nil
}

func (uc *AuthLoginUseCase) generateChallenge(user *entities.User, calimacoUser dtos.CalimacoLoginUser) (string, error) {
	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", user.ID, challengeId)

	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	fmt.Println(redisKey)

	now := time.Now().UTC()
	payload := dtos.AuthLoginPayload{
		UserId:          int(user.ID),
		CalimacoId:      calimacoUser.UserID,
		CalimacoSession: calimacoUser.Session,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return "", appErrors.NewInternalException("Error al codificar la data ", err)
	}

	if err := uc.redisService.Set(redisKey, string(dataBytes), 300); err != nil {
		return "", appErrors.NewInternalException("Error al insertar a redis ", err)
	}

	return challengeId, nil
}
