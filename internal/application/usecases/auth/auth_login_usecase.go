package auth

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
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
	company         string
}

func NewAuthLoginUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, redisService *cache.RedisCache) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		redisService:    redisService,
		company:         "ATP",
	}
}

func (uc *AuthLoginUseCase) Execute(rq *requests.AuthLoginRequest) (*responses.UseCaseBaseResponse[any], error) {

	var response responses.UseCaseBaseResponse[any]

	calimacoResponse, err := uc.calimacoGateway.Login(rq.Alias, rq.Password, rq.Captcha, uc.company)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
	}

	if calimacoResponse.Result != "OK" {
		if calimacoResponse.Code == 2 {
			return nil, appErrors.NewUnauthorizedException("Credenciales inválidas", appcode.AuthInvalidCredentials, nil)
		}
		return nil, appErrors.NewBadRequestException("Hubo un error en el login", "", nil)
	}

	calimacoUser := calimacoResponse.User

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", "", err)
	}

	// if user doesnt exist in DB , register them
	if user == nil {
		user, err = uc.registerUser(calimacoUser)

		if err != nil {
			return nil, err
		}
	}

	response.Code = appcode.SuccessLogin
	if !user.TwoFAActive && user.SuggestEnableTwofa {
		response.Code = appcode.SuggestEnableTwoFA
	}
	response.Data = calimacoResponse

	// if the 2FA step is active, we must generate a challenge
	if user.TwoFAActive {
		challenge, err := uc.generateChallenge(user, calimacoUser)
		if err != nil {
			return nil, err
		}

		response.Code = appcode.AuthPendingTwoFA
		response.Data = challenge
	}

	return &response, nil
}

func (uc *AuthLoginUseCase) registerUser(calimacoUser dtos.CalimacoLoginUser) (*entities.User, error) {
	now := time.Now().UTC()

	// secretKey, err := utils.GenerateKey(32)
	secretKey := utils.GenerateClientSecret()

	user := &entities.User{
		CalimacoID:         int64(calimacoUser.UserID),
		Alias:              calimacoUser.Alias,
		TwoFAActive:        false,
		TwoFAMethod:        string(twofamethod.SMS),
		TwoFASecret:        secretKey,
		LastLoginAt:        &now,
		SuggestEnableTwofa: true,
	}

	if err := uc.userRepository.Create(user); err != nil {
		return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", "", err)
	}

	return user, nil
}

func (uc *AuthLoginUseCase) generateChallenge(user *entities.User, calimacoUser dtos.CalimacoLoginUser) (*dtos.MfaChallengeDto, error) {
	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", user.ID, challengeId)

	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	fmt.Println(redisKey)

	now := time.Now().UTC()
	payload := dtos.MfaChallengePayload{
		UserId:          int(user.ID),
		CalimacoId:      calimacoUser.UserID,
		CalimacoSession: calimacoUser.Session,
		Type:            challengetype.Authentication,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	if err := uc.redisService.Set(redisKey, string(dataBytes), 300); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	challengeResult := dtos.MfaChallengeDto{ChallengeId: challengeId}

	return &challengeResult, nil
}
