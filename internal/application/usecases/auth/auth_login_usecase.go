package auth

import (
	"fmt"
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
	// login validation
	calimacoUser, err := uc.validateLogin(rq.Alias, rq.Password, rq.Captcha)

	if err != nil {
		return nil, err
	}

	//verify if user exists in db
	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

	if err != nil {
		return nil, appErrors.NewInternalException(
			"No se pudo consultar el usuario en la base de datos",
			appcode.AuthUserQueryFailed,
			err,
		)
	}

	// if user doesnt exist in DB, so register it
	if user == nil {
		user, err = uc.registerUser(calimacoUser)

		if err != nil {
			return nil, err
		}
	}

	// validate device
	userDevice, isValidDevice, _ := uc.mfaDeviceService.ValidateDevice(rq.DeviceId, user.ID)

	var deviceId string
	var isTrustDevice = false
	var isModifiedDevice = false
	if userDevice != nil {
		deviceId = userDevice.DeviceID
		isTrustDevice = userDevice.IsTrusted
		// compare fingerprints
		incomingFingerprint, _ := uc.mfaDeviceService.GenerateFingerprint(clientDeviceInfo)
		isModifiedDevice = incomingFingerprint != userDevice.DeviceFingerprint
	}

	fmt.Printf("deviceId %s\n", deviceId)
	fmt.Printf("isTrustDevice %t\n", isTrustDevice)
	fmt.Printf("isValidDevice %t\n", isValidDevice)
	fmt.Printf("isModifiedDevice %t\n", isModifiedDevice)

	//TODO: go through the rules engine
	var rulesApproved = true
	var rulesRejectedReason = "LOGIN_NOT_ALLOWED"

	var response responses.UseCaseBaseResponse[responses.AuthLoginResponse]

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
	// 	// TODO: SUGERIR MFA
	// } else if !user.MfaActive && isValidDevice && !user.MfaSuggestion {
	// 	// TODO: RETORNA CREDENCIALES
	// } else if !user.MfaActive && !isValidDevice {
	// 	// TODO: crea device id
	// 	// TODO: RETORNA CREDENCIALES
	// }

	// If the device has been modified or is invalid and the user's MFA is active, send a challenge.
	// when challenge is sent, the credencials are delivered once the challenge is verified
	if user.MfaActive && (!isValidDevice || !isTrustDevice || isModifiedDevice) {
		challengeResp, err := uc.mfaGenerateChallengeUseCase.Execute(requests.MfaGenerateChallengeRequest{
			Type:            constants.ChallengeTypeLogin,
			DeliveryMethod:  user.MfaMethod,
			CalimacoSession: calimacoUser.Session,
			DeviceId:        deviceId,
		})

		if err != nil {
			return nil, err
		}

		response.Code = appcode.AuthPendingMfa
		response.Data = responses.AuthLoginResponse{
			ChallengeId:    challengeResp.Data.ChallengeId,
			DeliveryMethod: challengeResp.Data.DeliveryMethod,
			Destination:    challengeResp.Data.Destination,
			Ttl:            challengeResp.Data.Ttl,
		}
	} else {
		response.Code = appcode.AuthSuccessLogin

		suggestActivateMfa := !user.MfaActive && isValidDevice && user.MfaSuggestion
		isNewDevice := !user.MfaActive && !isValidDevice

		if suggestActivateMfa {
			response.Code = appcode.AuthSuggestMfa
			response.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
		}

		if isNewDevice {
			userDevice, err = uc.mfaDeviceService.RegisterDevice(user.ID, clientDeviceInfo, "v1")

			if err != nil {
				return nil, appErrors.NewInternalException(
					"No se pudo registrar el nuevo dispositivo",
					appcode.MfaDeviceRegistrationFailed,
					err,
				)
			}

			deviceId = userDevice.DeviceID
			isTrustDevice = userDevice.IsTrusted
		}

		if isModifiedDevice {
			// modify device
			if err := uc.mfaDeviceService.UpdateDeviceInfo(deviceId, clientDeviceInfo); err != nil {
				// return nil, appErrors.NewInternalException("Error al actualizar la informacion del dispositivo", "", err)
				return nil, appErrors.NewInternalException(
					"No se pudo actualizar la información del dispositivo",
					appcode.MfaDeviceUpdateFailed,
					err,
				)
			}
		}

		// Generate acces token (for authorization, granting permission to access protected resources)
		accessToken, err := uc.tokenSignerService.GenerateAccessToken(dtos.AuthAccessTokenPayload{
			UserId:     user.ID,
			CalimacoId: user.CalimacoID,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {
			return nil, appErrors.NewInternalException(
				"No se pudo generar el token de acceso",
				appcode.AuthAccessTokenGenerationFailed,
				err,
			)

		}

		// Generate id token (contains encrypted user information)
		idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
			UserId:       user.ID,
			CalimacoUser: *calimacoUser,
		})

		if err != nil {
			// return nil, err
			return nil, appErrors.NewInternalException(
				"No se pudo generar el ID token",
				appcode.AuthIdTokenGenerationFailed,
				err,
			)

		}

		uc.mfaDeviceService.UpdateLastLogin(deviceId)

		response.Data.AccessToken = accessToken
		response.Data.CalimacoSession = calimacoUser.Session
		response.Data.IdToken = idToken
		response.Data.DeviceId = deviceId
		response.Data.IsTrustedDevice = &isTrustDevice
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
	response *responses.UseCaseBaseResponse[responses.AuthLoginResponse],
	reason string,
	user *entities.User,
	calimacoUser *dtos.CalimacoUser,
	deviceId string,
) error {
	switch reason {
	case "LOGIN_NOT_ALLOWED":
		return appErrors.NewUnauthorizedException(
			"Acceso denegado por reglas de seguridad. El usuario no tiene permitido iniciar sesión.",
			appcode.AuthLoginNotAllowed,
			nil,
		)
	case "MFA_REQUIRED":
		if user.MfaMethod == "" {
			idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
				UserId:       user.ID,
				CalimacoUser: *calimacoUser,
			})

			if err != nil {
				return appErrors.NewInternalException(
					"No se pudo generar el ID token para sugerir activación de MFA",
					appcode.AuthIdTokenGenerationFailed,
					err,
				)
			}

			response.Code = appcode.AuthRequireMfa
			response.Data.IdToken = idToken
			response.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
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

			response.Code = appcode.AuthPendingMfa
			response.Data = responses.AuthLoginResponse{
				ChallengeId:    challengeResp.Data.ChallengeId,
				DeliveryMethod: challengeResp.Data.DeliveryMethod,
				Destination:    challengeResp.Data.Destination,
				Ttl:            challengeResp.Data.Ttl,
			}
		}
		return nil
	default:
		return appErrors.NewUnauthorizedException(
			"Acceso denegado por una regla desconocida",
			appcode.AuthRuleRejectedUnknown,
			nil,
		)
	}
}
