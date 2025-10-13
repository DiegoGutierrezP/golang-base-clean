package auth

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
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
	calimacoGateway     *gateways.CalimacoGateway
	authService         *services.AuthService
	userRepository      *repositories.UserRepository
	mfaChallengeUseCase *mfa.MfaChallengeSessionUseCase
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	authService *services.AuthService,
	userRepository *repositories.UserRepository,
	mfaChallengeUseCase *mfa.MfaChallengeSessionUseCase,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway:     calimacoGateway,
		authService:         authService,
		userRepository:      userRepository,
		mfaChallengeUseCase: mfaChallengeUseCase,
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

	//TODO: change logic to know when activate the 2fa flow
	// if the 2FA step is active, we must generate a challenge
	if user.TwoFAActive {
		challengeResp, err := uc.mfaChallengeUseCase.Execute(&requests.MfaChallengeRequest{
			CalimacoSession: calimacoUser.Session,
			Type:            challengetype.Authentication,
		})

		if err != nil {
			return nil, err
		}

		validationError := appErrors.NewCustomException(appErrors.AppError{
			StatusCode: 409,
			Message:    "Flujo 2FA es requerido",
			Data:       challengeResp.Data,
		})

		return nil, validationError
	}

	accessToken, err := uc.authService.GenerateAccessToken(dtos.AuthTokenPayload{
		UserId:     user.ID,
		CalimacoId: user.CalimacoID,
		Email:      calimacoUser.Email,
		Phone:      calimacoUser.Mobile,
	})

	if err != nil {
		return nil, err
	}

	response.Data = dtos.AuthLoginDto{
		AccessToken:      accessToken,
		CalimacoSession:  calimacoUser.Session,
		Signature:        "signature123",
		CalimacoResponse: calimacoResponse,
	}

	return &response, nil
}

func (uc *AuthLoginUseCase) registerUser(calimacoUser dtos.CalimacoUser) (*entities.User, error) {
	now := time.Now().UTC()

	// secretKey, err := utils.GenerateKey(32)
	secretKey := utils.GenerateClientSecret()

	user := &entities.User{
		CalimacoID:         calimacoUser.UserID,
		Alias:              calimacoUser.Alias,
		TwoFAActive:        false,
		TwoFAMethod:        twofamethod.SMS, // TODO: change this
		TwoFASecret:        secretKey,
		LastLoginAt:        &now,
		SuggestEnableTwofa: true,
	}

	if err := uc.userRepository.Create(user); err != nil {
		return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", "", err)
	}

	return user, nil
}
