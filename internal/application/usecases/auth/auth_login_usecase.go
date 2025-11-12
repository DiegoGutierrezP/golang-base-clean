package auth

import (
	"context"
	"fmt"
	"log"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/entities"
	rulerpb "msa-auth-mfa/internal/domain/proto/ruler"
	"msa-auth-mfa/internal/infrastructure/gateways"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	pkgdtos "msa-auth-mfa/pkg/dtos"
	"msa-auth-mfa/pkg/utils"
	"strconv"
	"strings"
	"time"
)

type AuthLoginUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaDeviceService    *services.MfaDeviceService
	mfaChallengeService *services.MfaChallengeService
	userRepository      *repositories.UserRepository
	ruleEngineClient    *grpccli.RuleEngineClient
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaDeviceService *services.MfaDeviceService,
	mfaChallengeService *services.MfaChallengeService,
	userRepository *repositories.UserRepository,
	ruleEngineClient *grpccli.RuleEngineClient,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaDeviceService:    mfaDeviceService,
		mfaChallengeService: mfaChallengeService,
		userRepository:      userRepository,
		ruleEngineClient:    ruleEngineClient,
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

	// go through the rules engine
	restrictionType, err := uc.ruleEngineEvaluation(user.ID, userDevice, clientDeviceInfo)

	if err != nil {
		return nil, appErrors.NewInternalException(
			"Ocurrio un error al consultar el motor de reglas",
			"",
			err,
		)
	}

	var response responses.UseCaseBaseResponse[responses.AuthLoginResponse]

	if restrictionType != nil {
		if err := uc.rejectedRulesHandler(&response, *restrictionType, user, calimacoUser); err != nil {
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
		idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
			UserId:       user.ID,
			CalimacoUser: *calimacoUser,
		})

		if err != nil {
			return nil, appErrors.NewInternalException(
				"No se pudo generar el ID token",
				appcode.AuthIdTokenGenerationFailed,
				err,
			)
		}

		challengeId, err := uc.generateChallengeRequest(user.ID, calimacoUser)

		if err != nil {
			return nil, err
		}

		response.Code = appcode.AuthPendingMfa
		response.Data.IdToken = idToken
		response.Data.ChallengeId = challengeId
		response.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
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

func (uc *AuthLoginUseCase) rejectedRulesHandler(
	response *responses.UseCaseBaseResponse[responses.AuthLoginResponse],
	restrictionType constants.LoginRestrictionType,
	user *entities.User,
	calimacoUser *dtos.CalimacoUser,
) error {
	switch restrictionType {
	case constants.LoginRestrictionTypeLoginNotAllowed:
		return appErrors.NewUnauthorizedException(
			"Acceso denegado por reglas de seguridad. El usuario no tiene permitido iniciar sesión.",
			appcode.AuthLoginNotAllowed,
			nil,
		)
	case constants.LoginRestrictionTypeMfaRequired:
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

		challengeId, err := uc.generateChallengeRequest(user.ID, calimacoUser)

		if err != nil {
			return err
		}

		response.Code = appcode.AuthPendingMfa
		response.Data.IdToken = idToken
		response.Data.ChallengeId = challengeId
		response.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
		return nil
	default:
		return appErrors.NewUnauthorizedException(
			"Acceso denegado por una regla desconocida",
			appcode.AuthRuleRejectedUnknown,
			nil,
		)
	}
}

func (uc *AuthLoginUseCase) ruleEngineEvaluation(
	userId int64,
	userDevice *entities.UserDevice,
	clientDeviceInfo *pkgdtos.ClientDeviceInfo,
) (*constants.LoginRestrictionType, error) {

	var deviceId string
	var isTrustDevice = false
	if userDevice != nil {
		deviceId = userDevice.DeviceID
		isTrustDevice = userDevice.IsTrusted
	}

	systemData := &rulerpb.System{
		AppName:  "MFA",
		UserId:   strconv.Itoa(int(userId)),
		DeviceId: deviceId,
	}

	payloadData := &rulerpb.Payload{
		Ip:             clientDeviceInfo.IP,
		Referer:        clientDeviceInfo.Referer,
		AcceptLanguage: clientDeviceInfo.AcceptLanguage,
		UserAgent:      clientDeviceInfo.UserAgent,
		ContentType:    clientDeviceInfo.ContentType,
		Origin:         clientDeviceInfo.Origin,
		Host:           clientDeviceInfo.Host,
	}

	exceptionsData := &rulerpb.Exceptions{
		IsTrustedDevice: isTrustDevice,
	}

	log.Printf("systemData: %+v", systemData)
	log.Printf("payloadData: %+v", payloadData)
	log.Printf("exceptionsData: %+v", exceptionsData)

	reResp, err := uc.ruleEngineClient.CallEvaluateUser(context.TODO(), systemData, payloadData, exceptionsData)

	if err != nil {
		log.Printf("Error en EvaluateUser: %v", err)
		return nil, err
	}

	log.Printf("reResp: %+v", reResp)

	var restrictionType *constants.LoginRestrictionType
	if reResp.Result.Blocking != nil && *reResp.Result.Blocking {
		restriction := constants.LoginRestrictionTypeLoginNotAllowed
		restrictionType = &restriction
	} else if reResp.Result.NoBlocking != nil && *reResp.Result.NoBlocking {
		restriction := constants.LoginRestrictionTypeMfaRequired
		restrictionType = &restriction
	}

	log.Println("restrictionType:", restrictionType)

	return restrictionType, nil
}

func (uc *AuthLoginUseCase) generateChallengeRequest(userId int64, calimacoUser *dtos.CalimacoUser) (string, error) {
	challengeId := uc.mfaChallengeService.GenerateChallengeId(userId)

	// create new challenge
	now := time.Now().UTC()
	challengePayload := dtos.MfaChallengePayload{
		ChallengeId:     challengeId,
		Type:            constants.ChallengeTypeLogin,
		UserId:          userId,
		CalimacoId:      calimacoUser.UserID,
		CalimacoSession: calimacoUser.Session,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	ttl := time.Duration(300) * time.Second // 5 minutes

	_, err := uc.mfaChallengeService.SetWithTtl(challengeId, challengePayload, ttl)
	if err != nil {
		return "", appErrors.NewInternalException("No se pudo registrar el desafío MFA en Redis", appcode.MfaChallengeRedisSetFailed, err)
	}

	return challengeId, nil
}
