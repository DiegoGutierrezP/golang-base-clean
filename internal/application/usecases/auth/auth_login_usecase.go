package auth

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
	"strings"
)

type AuthLoginUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaDeviceService    *services.MfaDeviceService
	userRepository      *repositories.UserRepository
	mfaChallengeUseCase *mfa.MfaChallengeUseCase
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaDeviceService *services.MfaDeviceService,
	userRepository *repositories.UserRepository,
	mfaChallengeUseCase *mfa.MfaChallengeUseCase,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaDeviceService:    mfaDeviceService,
		userRepository:      userRepository,
		mfaChallengeUseCase: mfaChallengeUseCase,
	}
}

func (uc *AuthLoginUseCase) Execute(rq requests.AuthLoginRequest) (*responses.UseCaseBaseResponse[any], error) {

	calimacoUser, err := uc.validateLogin(rq.Alias, rq.Password, rq.Captcha)

	if err != nil {
		return nil, err
	}

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", "", err)
	}

	// if user doesnt exist in DB , register them
	if user == nil {
		user, err = uc.registerUser(*calimacoUser)

		if err != nil {
			return nil, err
		}
	}

	isValidDevice, userDevice, _ := uc.mfaDeviceService.ValidateDevice(rq.DeviceId, user.ID)

	//TODO: go through the rules engine
	var rulesApproved = true
	var rulesRejectedReason = ""

	if !rulesApproved {
		switch rulesRejectedReason {
		case "LOGIN_NOT_ALLOWED":
			return nil, appErrors.NewUnauthorizedException("Error de reglas, no puede ingresar al login", "", nil)
		case "2FA_REQUIRED":
			if user.TwoFAMethod == "" {
				// TODO: CONFIGURAR 2FA REQUERIDO
			} else {
				// TODO: ENVIA CODE
			}
		}

		return nil, nil
	}

	// if user.TwoFAActive && isValidDevice {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if user.TwoFAActive && !isValidDevice {
	// 	// TODO: ENVIA CODE
	// } else if !user.TwoFAActive && isValidDevice && user.TwoFASuggestion {
	// 	// TODO: SUGERIR 2FA
	// } else if !user.TwoFAActive && isValidDevice && !user.TwoFASuggestion {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if !user.TwoFAActive && !isValidDevice {
	// 	// TODO: crea device id
	// 	// TODO: RETORNA CREDENCIALES
	// }

	// if isValidDevice && (user.TwoFAActive || (!user.TwoFAActive && !user.TwoFASuggestion)) {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if isValidDevice && !user.TwoFAActive && user.TwoFASuggestion {
	// 	// TODO: SUGERIR 2FA
	// } else if !isValidDevice && !user.TwoFAActive {
	// 	// TODO: crea device id
	// 	// TODO: RETORNA CREDENCIALES
	// } else if !isValidDevice && user.TwoFAActive {
	// 	// TODO: ENVIA CODE
	// }

	var response responses.UseCaseBaseResponse[any]

	if !isValidDevice && user.TwoFAActive {
		// GENERA CHALLENGE LOGIN

		mfaSession, err := uc.tokenSignerService.GenerateMfaSession(dtos.MfaSessionPayload{
			UserId:     user.ID,
			CalimacoId: user.CalimacoID,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {
			return nil, err
		}

		challengeResp, err := uc.mfaChallengeUseCase.Execute(requests.MfaChallengeRequest{
			Type:           challengetype.Login,
			DeliveryMethod: user.TwoFAMethod,
		}, &calimacoUser.Session, nil)

		if err != nil {
			return nil, err
		}

		response.Code = appcode.MfaLoginChallengeCreated
		response.Data = dtos.AuthLoginDto{
			MfaSession:     mfaSession,
			ChallengeId:    challengeResp.Data.ChallengeId,
			DeliveryMethod: challengeResp.Data.DeliveryMethod,
			Destination:    challengeResp.Data.Destination,
			Ttl:            challengeResp.Data.Ttl,
		}
	} else {
		response.Code = appcode.SuccessLogin

		if isValidDevice && !user.TwoFAActive && user.TwoFASuggestion {
			// SUGERIR 2FA
			response.Code = appcode.MfaSuggestActivate
		}

		if !isValidDevice && !user.TwoFAActive {
			// CREA DEVICE
			userDevice, err = uc.mfaDeviceService.GenerateDevice(user.ID, dtos.MfaGenerateDeviceDto{})

			if err != nil {
				return nil, err
			}
		}

		accessToken, err := uc.tokenSignerService.GenerateAccessToken(dtos.AuthTokenPayload{
			UserId:     user.ID,
			CalimacoId: user.CalimacoID,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {
			return nil, err
		}

		uc.mfaDeviceService.UpdateLoginAt(userDevice.DeviceID)

		// RETORNA CREDENCIALES
		response.Data = dtos.AuthLoginDto{
			DeviceId:        userDevice.DeviceID,
			AccessToken:     accessToken,
			CalimacoSession: calimacoUser.Session,
			CalimacoUser:    calimacoUser,
		}
	}

	return &response, nil
}

func (uc *AuthLoginUseCase) validateLogin(alias string, password string, captcha string) (*dtos.CalimacoUser, error) {
	loginResponse, err := uc.calimacoGateway.Login(alias, password, captcha)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
	}

	if !loginResponse.IsSuccess() {
		return nil, loginResponse.Error()
	}

	calimacoSession := loginResponse.User.Session

	calimacoResponse, err := uc.calimacoGateway.ValidateSession(calimacoSession)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User
	calimacoUser.Session = calimacoSession

	return &calimacoUser, nil
}

func (uc *AuthLoginUseCase) registerUser(calimacoUser dtos.CalimacoUser) (*entities.User, error) {

	secretKey := utils.GenerateClientSecret()

	user := &entities.User{
		CalimacoID:      calimacoUser.UserID,
		Alias:           strings.ToLower(calimacoUser.Alias),
		TwoFAActive:     false,
		TwoFASecret:     secretKey,
		TwoFASuggestion: true,
	}

	if err := uc.userRepository.Create(user); err != nil {
		return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", "", err)
	}

	return user, nil
}
