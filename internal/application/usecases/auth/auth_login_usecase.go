package auth

import (
	"context"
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

	"go.uber.org/zap"
)

type AuthLoginUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaDeviceService    *services.MfaDeviceService
	mfaChallengeService *services.MfaChallengeService
	userRepository      *repositories.UserRepository
	ruleEngineClient    *grpccli.RuleEngineClient
	logger              *zap.Logger
}

func NewAuthLoginUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaDeviceService *services.MfaDeviceService,
	mfaChallengeService *services.MfaChallengeService,
	userRepository *repositories.UserRepository,
	ruleEngineClient *grpccli.RuleEngineClient,
	logger *zap.Logger,
) *AuthLoginUseCase {
	return &AuthLoginUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaDeviceService:    mfaDeviceService,
		mfaChallengeService: mfaChallengeService,
		userRepository:      userRepository,
		ruleEngineClient:    ruleEngineClient,
		logger:              logger,
	}
}

func (uc *AuthLoginUseCase) Execute(rq requests.AuthLoginRequest, clientDeviceInfo *pkgdtos.ClientDeviceInfo) (
	*responses.UseCaseBaseResponse[responses.AuthLoginResponse],
	error,
) {
	uc.logger.Info(
		"Login execute started",
		zap.String("alias", rq.Alias),
		zap.String("deviceId", rq.DeviceId),
	)

	// login validation
	calimacoUser, err := uc.validateLogin(rq.Alias, rq.Password, rq.Captcha)

	if err != nil {
		uc.logger.Error(
			"Error calimaco validate login",
			zap.Error(err),
		)
		return nil, err
	}

	//verify if user exists in db
	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

	if err != nil {
		uc.logger.Error(
			"No se pudo consultar el usuario en la base de datos",
			zap.Int64("calimacoId", calimacoUser.UserID),
		)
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
			uc.logger.Error(
				"Error al registrar al usuario",
				zap.Int64("calimacoId", calimacoUser.UserID),
			)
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

	uc.logger.Info(
		"Validacion de dispositivo",
		zap.String("deviceId", deviceId),
		zap.Bool("isTrustDevice", isTrustDevice),
		zap.Bool("isValidDevice", isValidDevice),
		zap.Bool("isModifiedDevice", isModifiedDevice),
	)

	// go through the rules engine
	restrictionType, err := uc.ruleEngineEvaluation(user.ID, userDevice, clientDeviceInfo)

	if err != nil {
		uc.logger.Error(
			"Ocurrio un error al consultar el motor de reglas",
			zap.Int64("CalimacoId", calimacoUser.UserID),
			zap.Int64("UserId", user.ID),
		)
		return nil, appErrors.NewInternalException(
			"Ocurrio un error al consultar el motor de reglas",
			appcode.AuthRuleEngineFailed,
			err,
		)
	}

	var response responses.UseCaseBaseResponse[responses.AuthLoginResponse]

	if restrictionType != nil {
		if err := uc.rejectedRulesHandler(&response, *restrictionType, user, calimacoUser); err != nil {
			return nil, err
		}

		uc.logger.Info("Login execute finished", zap.String("code", string(response.Code)))
		return &response, nil
	}

	// If the device has been modified or is invalid and the user's MFA is active, send a challenge.
	// when challenge is sent, the credencials are delivered once the challenge is verified
	if user.MfaActive && (!isValidDevice || !isTrustDevice || isModifiedDevice) {
		uc.logger.Info("Flujo MFA es requerido",
			zap.Int64("calimacoId", calimacoUser.UserID),
			zap.Int64("userId", user.ID),
			zap.Error(err),
		)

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

		// suggestActivateMfa := !user.MfaActive && isValidDevice && user.MfaSuggestion
		suggestActivateMfa := !user.MfaActive && user.MfaSuggestion
		isNewDevice := !user.MfaActive && !isValidDevice

		if suggestActivateMfa {

			uc.logger.Info("Suggest MFA activation",
				zap.Int64("calimacoId", calimacoUser.UserID),
				zap.Int64("userId", user.ID),
			)

			response.Code = appcode.AuthSuggestMfa
			response.Data.MfaDeliveryOptions = calimacoUser.GetMfaDeliveryOptions()
		}

		if isNewDevice {

			uc.logger.Info("Nuevo Dispositivo MFA",
				zap.Int64("calimacoId", calimacoUser.UserID),
				zap.Int64("userId", user.ID),
			)

			userDevice, err = uc.mfaDeviceService.RegisterDevice(user.ID, clientDeviceInfo, "v1")

			if err != nil {

				uc.logger.Error("No se pudo registrar el nuevo dispositivo",
					zap.Int64("calimacoId", calimacoUser.UserID),
					zap.Int64("userId", user.ID),
				)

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
			uc.logger.Info("Dispositivo detectado como modificado",
				zap.Int64("calimacoId", calimacoUser.UserID),
				zap.Int64("userId", user.ID),
				zap.Int64("deviceId", userDevice.ID),
			)

			// modify device
			if err := uc.mfaDeviceService.UpdateDeviceInfo(deviceId, clientDeviceInfo); err != nil {
				uc.logger.Error("No se pudo actualizar la información del dispositivo", zap.Error(err))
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
			uc.logger.Error("No se pudo generar el token de acceso", zap.Error(err))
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
			uc.logger.Error("No se pudo generar el ID token", zap.Error(err))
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

	uc.logger.Info("Login execute finished", zap.String("code", string(response.Code)))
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

	uc.logger.Info("Rule engine evaluate - payload request",
		zap.Any("systemData", systemData),
		zap.Any("payloadData", payloadData),
		zap.Any("exceptionsData", exceptionsData),
	)

	reResp, err := uc.ruleEngineClient.CallEvaluateUser(context.TODO(), systemData, payloadData, exceptionsData)

	if err != nil {
		uc.logger.Error("Error en EvaluateUser", zap.Error(err))
		return nil, err
	}

	uc.logger.Info("Rule engine evaluate - response",
		zap.Any("reResp", reResp),
	)

	var restrictionType *constants.LoginRestrictionType
	if reResp.Result.Blocking != nil && reResp.Result.Blocking.Value {
		restriction := constants.LoginRestrictionTypeLoginNotAllowed
		restrictionType = &restriction
	} else if reResp.Result.NoBlocking != nil && reResp.Result.NoBlocking.Value {
		restriction := constants.LoginRestrictionTypeMfaRequired
		restrictionType = &restriction
	}

	uc.logger.Info("Rule engine - Tipo de restriccion",
		zap.Any("restrictionType", restrictionType),
	)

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
