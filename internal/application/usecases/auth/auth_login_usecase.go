package auth

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type AuthLoginUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	mfaService      *services.MfaService
	userRepository  *repositories.UserRepository
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaService *services.MfaService,
	userRepository *repositories.UserRepository,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway: calimacoGateway,
		mfaService:      mfaService,
		userRepository:  userRepository,
	}
}

func (uc *AuthLoginUseCase) Execute(rq *requests.AuthLoginRequest) (*responses.UseCaseBaseResponse[any], error) {

	calimacoResponse, err := uc.calimacoGateway.Login(rq.Alias, rq.Password, rq.Captcha)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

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

	var response responses.UseCaseBaseResponse[any]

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
		CalimacoID:         calimacoUser.UserID,
		Alias:              calimacoUser.Alias,
		TwoFAActive:        false,
		TwoFAMethod:        twofamethod.SMS,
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
	challengeId := utils.GenerateChallengeId(user.ID)
	redisKey := utils.ChallengeRedisKey(challengeId)

	now := time.Now().UTC()
	payload := dtos.MfaChallengePayload{
		UserId:          user.ID,
		CalimacoId:      calimacoUser.UserID,
		CalimacoSession: calimacoUser.Session,
		Type:            challengetype.Authentication,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if _, err := uc.mfaService.SetChallenge(redisKey, payload); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	challengeResult := dtos.MfaChallengeDto{ChallengeId: challengeId}

	return &challengeResult, nil
}
