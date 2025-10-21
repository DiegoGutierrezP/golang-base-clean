package auth

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	pkgdtos "msa-auth-mfa/pkg/dtos"
	"msa-auth-mfa/pkg/utils"
	"strings"
)

type AuthLoginUseCase struct {
	calimacoGateway             *gateways.CalimacoGateway
	tokenSignerService          *services.TokenSignerService
	mfaDeviceService            *services.MfaDeviceService
	userRepository              *repositories.UserRepository
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaDeviceService *services.MfaDeviceService,
	userRepository *repositories.UserRepository,
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway:             calimacoGateway,
		tokenSignerService:          tokenSignerService,
		mfaDeviceService:            mfaDeviceService,
		userRepository:              userRepository,
		mfaGenerateChallengeUseCase: mfaGenerateChallengeUseCase,
	}
}

func (uc *AuthLoginUseCase) Execute(rq requests.AuthLoginRequest, clientDeviceInfo *pkgdtos.ClientDeviceInfo) (
	*responses.UseCaseBaseResponse[responses.AuthLoginResponse],
	error,
) {

	calimacoUser, err := uc.validateLogin(rq.Alias, rq.Password, rq.Captcha)

	if err != nil {
		return nil, err
	}

	//verify if client exists in mfs db
	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", "", err)
	}

	// if user doesnt exist in DB, so register it
	if user == nil {
		user, err = uc.registerUser(calimacoUser)

		if err != nil {
			return nil, err
		}
	}

	// validate device id
	isValidDevice, userDevice, _ := uc.mfaDeviceService.ValidateDevice(rq.DeviceId, user.ID)

	var deviceId string
	if isValidDevice {
		deviceId = userDevice.DeviceID
	}

	//TODO: go through the rules engine
	var rulesApproved = true
	var rulesRejectedReason = "MFA_REQUIRED"

	var response = responses.UseCaseBaseResponse[responses.AuthLoginResponse]{
		Code: appcode.AuthSuccessLogin,
	}

	if !rulesApproved {
		if err := uc.handleRejectedRules(&response, rulesRejectedReason, user, calimacoUser, deviceId); err != nil {
			return nil, err
		}

		return &response, nil
	}

	// if user.MfaActive && isValidDevice {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if user.MfaActive && !isValidDevice {
	// 	// TODO: ENVIA CODE
	// } else if !user.MfaActive && isValidDevice && user.MfaSuggestion {
	// 	// TODO: SUGERIR 2FA
	// } else if !user.MfaActive && isValidDevice && !user.MfaSuggestion {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if !user.MfaActive && !isValidDevice {
	// 	// TODO: crea device id
	// 	// TODO: RETORNA CREDENCIALES
	// }

	if !isValidDevice && user.MfaActive {
		// GENERATE LOGIN CHALLENGE

		challengeResp, err := uc.mfaGenerateChallengeUseCase.Execute(requests.MfaGenerateChallengeRequest{
			Type:            constants.ChallengeTypeLogin,
			DeliveryMethod:  user.MfaMethod,
			CalimacoSession: calimacoUser.Session,
			DeviceId:        deviceId,
		})

		if err != nil {
			return nil, err
		}

		response.Code = appcode.MfaChallengeCreated
		response.Data = responses.AuthLoginResponse{
			ChallengeId:    challengeResp.Data.ChallengeId,
			DeliveryMethod: challengeResp.Data.DeliveryMethod,
			Destination:    challengeResp.Data.Destination,
			Ttl:            challengeResp.Data.Ttl,
		}
	} else {
		var loginResponse responses.AuthLoginResponse

		if !user.MfaActive {
			if isValidDevice && user.MfaSuggestion {
				// SUGGEEST 2FA ACTIVATION
				response.Code = appcode.MfaSuggestActivate
				loginResponse.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()

			} else if !isValidDevice {
				// CREATE A TRUST DEVICE
				userDevice, err = uc.mfaDeviceService.GenerateDevice(user.ID, dtos.MfaGenerateDeviceDto{
					IP:             clientDeviceInfo.IP,
					UserAgent:      clientDeviceInfo.UserAgent,
					AcceptLanguage: clientDeviceInfo.AcceptLanguage,
					RulesetVersion: "v1",
				})

				if err != nil {
					return nil, err
				}

				deviceId = userDevice.DeviceID
			}
		}

		accessToken, err := uc.tokenSignerService.GenerateAccessToken(dtos.AuthAccessTokenPayload{
			UserId:     user.ID,
			CalimacoId: user.CalimacoID,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {
			return nil, err
		}

		idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
			UserId:       user.ID,
			CalimacoUser: *calimacoUser,
		})

		if err != nil {
			return nil, err
		}

		uc.mfaDeviceService.UpdateLastLogin(deviceId)

		// RETORNA CREDENCIALES
		loginResponse.DeviceId = deviceId
		loginResponse.AccessToken = accessToken
		loginResponse.CalimacoSession = calimacoUser.Session
		loginResponse.IdToken = idToken

		response.Data = loginResponse
	}

	return &response, nil
}

func (uc *AuthLoginUseCase) validateLogin(alias string, password string, captcha string) (*dtos.CalimacoUser, error) {
	loginResponse, err := uc.calimacoGateway.Login(alias, password, captcha)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", appcode.CalimacoApiFailed, err)
	}

	if !loginResponse.IsSuccess() {
		return nil, loginResponse.Error()
	}

	calimacoSession := loginResponse.User.Session

	calimacoResponse, err := uc.calimacoGateway.ValidateSession(calimacoSession)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", appcode.CalimacoApiFailed, err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User
	calimacoUser.Session = calimacoSession

	return &calimacoUser, nil
}

func (uc *AuthLoginUseCase) registerUser(calimacoUser *dtos.CalimacoUser) (*entities.User, error) {

	secretKey := utils.GenerateClientSecret()

	user := &entities.User{
		CalimacoID:    calimacoUser.UserID,
		Alias:         strings.ToLower(calimacoUser.Alias),
		MfaActive:     false,
		MfaSecret:     secretKey,
		MfaSuggestion: true,
	}

	if err := uc.userRepository.Create(user); err != nil {
		return nil, appErrors.NewInternalException("Error al crear el usuario en nuestra bd ", "", err)
	}

	return user, nil
}

func (uc *AuthLoginUseCase) handleRejectedRules(
	loginResponse *responses.UseCaseBaseResponse[responses.AuthLoginResponse],
	reason string,
	user *entities.User,
	calimacoUser *dtos.CalimacoUser,
	deviceId string,
) error {
	switch reason {
	case "LOGIN_NOT_ALLOWED":
		return appErrors.NewUnauthorizedException("Error de reglas, no puede ingresar al login", "", nil)
	case "MFA_REQUIRED":
		if user.MfaMethod == "" {
			idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
				UserId:       user.ID,
				CalimacoUser: *calimacoUser,
			})

			if err != nil {
				return err
			}

			loginResponse.Code = appcode.MfaRequireActivate
			loginResponse.Data.IdToken = idToken
			loginResponse.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
		} else {
			challengeResp, err := uc.mfaGenerateChallengeUseCase.Execute(requests.MfaGenerateChallengeRequest{
				Type:            constants.ChallengeTypeLogin,
				DeliveryMethod:  user.MfaMethod,
				CalimacoSession: calimacoUser.Session,
				DeviceId:        deviceId,
			})

			if err != nil {
				return err
			}

			loginResponse.Code = appcode.MfaChallengeCreated
			loginResponse.Data = responses.AuthLoginResponse{
				ChallengeId:    challengeResp.Data.ChallengeId,
				DeliveryMethod: challengeResp.Data.DeliveryMethod,
				Destination:    challengeResp.Data.Destination,
				Ttl:            challengeResp.Data.Ttl,
			}
		}
		return nil
	default:
		return appErrors.NewUnauthorizedException("Rule rejected unknown", "", nil)
	}
}
