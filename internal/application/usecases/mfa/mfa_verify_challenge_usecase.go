package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	pkgdtos "msa-auth-mfa/pkg/dtos"
	"msa-auth-mfa/pkg/utils"

	"go.uber.org/zap"
)

type MfaVerifyChallengeUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaChallengeService *services.MfaChallengeService
	mfaDeviceService    *services.MfaDeviceService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
	logger              *zap.Logger
}

func NewMfaVerifyChallengeUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaChallengeService *services.MfaChallengeService,
	mfaDeviceService *services.MfaDeviceService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
	logger *zap.Logger,
) *MfaVerifyChallengeUseCase {
	return &MfaVerifyChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaChallengeService: mfaChallengeService,
		mfaDeviceService:    mfaDeviceService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
		logger:              logger,
	}
}

func (uc *MfaVerifyChallengeUseCase) Execute(rq requests.MfaVerifyChallengeRequest, clientDeviceInfo *pkgdtos.ClientDeviceInfo) (*responses.UseCaseBaseResponse[responses.MfaVerifyResponse], error) {
	uc.logger.Info(
		"MFA verify challenge execute started",
		zap.String("ChallengeId", rq.ChallengeId),
		zap.String("DeviceId", rq.DeviceId),
	)

	challenge, err := uc.mfaChallengeService.Get(rq.ChallengeId)
	if err != nil {
		uc.logger.Error("No se pudo obtener el desafío MFA",
			zap.String("ChallengeId", rq.ChallengeId),
			zap.String("DeviceId", rq.DeviceId))

		return nil, appErrors.NewBadRequestException(
			"No se pudo obtener el desafío MFA",
			appcode.MfaChallengeNotFound,
			err,
		)

	}

	user, err := uc.userRepository.FindById(challenge.UserId)

	if err != nil {
		uc.logger.Error("No se pudo obtener la información del usuario",
			zap.String("ChallengeId", rq.ChallengeId),
			zap.Int64("UserId", challenge.UserId),
			zap.String("DeviceId", rq.DeviceId))

		return nil, appErrors.NewInternalException(
			"No se pudo obtener la información del usuario",
			appcode.MfaUserQueryFailed,
			err,
		)

	}

	// validate device only if the challenge has value in deviceId parameter
	// validate the verification comes from the device where the challenge was generated
	if challenge.DeviceId != "" && challenge.DeviceId != rq.DeviceId {
		uc.logger.Warn("El dispositivo no coincide con el que generó el desafío",
			zap.String("ChallengeId", rq.ChallengeId),
			zap.String("ChallengeDeviceId", challenge.DeviceId),
			zap.String("DeviceId", rq.DeviceId))

		return nil, appErrors.NewUnauthorizedException(
			"El dispositivo no coincide con el que generó el desafío",
			appcode.MfaDeviceMismatch,
			nil,
		)
	}

	isOk := utils.VerifyOTP(rq.Otp, challenge.OtpHash, []byte(user.MfaSecret))

	uc.logger.Info("MFA challenge verify", zap.Bool("isOk", isOk))

	if !isOk {
		uc.logger.Warn("El código OTP es inválido", zap.String("ChallengeId", rq.ChallengeId))

		return nil, appErrors.NewUnauthorizedException(
			"El código OTP es inválido",
			appcode.MfaOtpInvalid,
			nil,
		)
	}

	if err := uc.mfaChallengeService.Delete(rq.ChallengeId); err != nil {
		uc.logger.Error("No se pudo eliminar el desafío MFA en Redis", zap.String("ChallengeId", rq.ChallengeId))

		return nil, appErrors.NewInternalException(
			"No se pudo eliminar el desafío MFA en Redis",
			appcode.MfaChallengeDeleteFailed,
			err,
		)

	}

	var respData responses.UseCaseBaseResponse[responses.MfaVerifyResponse]
	if err := uc.handleChallengeType(&respData, challenge, clientDeviceInfo); err != nil {
		uc.logger.Error("Error al manejar el tipo de respuesta", zap.String("ChallengeId", rq.ChallengeId), zap.Error(err))
		return nil, err
	}

	go uc.challengeRepository.MarkChallengeVerified(rq.ChallengeId)

	return &respData, nil
}

func (uc *MfaVerifyChallengeUseCase) handleChallengeType(
	respData *responses.UseCaseBaseResponse[responses.MfaVerifyResponse],
	payload *dtos.MfaChallengePayload,
	clientDeviceInfo *pkgdtos.ClientDeviceInfo,
) error {
	// challenge type
	switch payload.Type {
	// en caso de que el tipo de challenge sea AUTHENTICATION se duelve la data del usuario como parte del login
	case constants.ChallengeTypeLogin:
		calimacoResponse, err := uc.calimacoGateway.ValidateSession(payload.CalimacoSession)

		if err != nil {
			return appErrors.NewInternalException("Error al llamar la api calimaco ", appcode.CalimacoApiFailed, err)

		}

		if !calimacoResponse.IsSuccess() {
			return calimacoResponse.Error()
		}

		// agregar la session generada en el login
		calimacoUser := calimacoResponse.User
		calimacoUser.Session = payload.CalimacoSession

		accessToken, err := uc.tokenSignerService.GenerateAccessToken(dtos.AuthAccessTokenPayload{
			UserId:     payload.UserId,
			CalimacoId: payload.CalimacoId,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {

			return appErrors.NewInternalException(
				"No se pudo generar el token de acceso",
				appcode.AuthAccessTokenGenerationFailed,
				err,
			)

		}

		idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
			UserId:       payload.UserId,
			CalimacoUser: calimacoUser,
		})

		if err != nil {

			return appErrors.NewInternalException(
				"No se pudo generar el ID token",
				appcode.AuthIdTokenGenerationFailed,
				err,
			)

		}

		isTrustedDevice := false
		if payload.DeviceId == "" {
			userDevice, err := uc.mfaDeviceService.RegisterDevice(payload.UserId, clientDeviceInfo, "v1")

			if err != nil {
				return appErrors.NewInternalException(
					"No se pudo registrar el nuevo dispositivo",
					appcode.MfaDeviceRegistrationFailed,
					err,
				)
			}

			payload.DeviceId = userDevice.DeviceID
			isTrustedDevice = userDevice.IsTrusted
		} else {
			userDevice, err := uc.mfaDeviceService.FindUserDevice(payload.DeviceId, payload.UserId)

			if err != nil {
				return appErrors.NewInternalException(
					"No se pudo consultar el dispositivo en la base de datos",
					appcode.MfaDeviceQueryFailed,
					err,
				)
			}

			if userDevice == nil {
				return appErrors.NewInternalException(
					"No se pudo encontrar el dispositivo",
					appcode.MfaDeviceNotFound,
					err,
				)
			}

			isTrustedDevice = userDevice.IsTrusted

			// validate device fingerprint
			incomingFingerprint, _ := uc.mfaDeviceService.GenerateFingerprint(clientDeviceInfo)
			isModifiedDevice := incomingFingerprint != userDevice.DeviceFingerprint
			if isModifiedDevice {
				if err := uc.mfaDeviceService.UpdateDeviceInfo(payload.DeviceId, clientDeviceInfo); err != nil {
					return appErrors.NewInternalException("Error al actualizar la informacion del dispositivo", "", nil)
				}
			}

			isTrustedDevice = userDevice.IsTrusted
		}

		respData.Code = appcode.MfaLoginChallengeVerified
		respData.Data = responses.MfaVerifyResponse{
			AccessToken:     accessToken,
			CalimacoSession: payload.CalimacoSession,
			IdToken:         idToken,
			DeviceId:        payload.DeviceId,
			IsTrustedDevice: &isTrustedDevice,
		}

	// en caso de que el tipo de challenge sea AUTHORIZATION se debe generar un token JWT para acceder a los recursos protegidos
	case constants.ChallengeTypeAuthorization:

		mfaToken, err := uc.tokenSignerService.GenerateMfaToken(dtos.MfaTokenPayload{
			UserId:      payload.UserId,
			CalimacoId:  payload.CalimacoId,
			ChallengeId: payload.ChallengeId,
		})

		if err != nil {
			return appErrors.NewInternalException("No se pudo generar el token MFA", "", err)
		}

		respData.Code = appcode.MfaAuthorizationChallengeVerified
		respData.Data = responses.MfaVerifyResponse{
			MfaToken: mfaToken,
		}

	case constants.ChallengeTypeActivateMFA:
		isActivated := true
		err := uc.userRepository.UpdateMfaConfiguration(payload.UserId, &requests.MfaConfigurationRequest{
			DeliveryMethod: &payload.DeliveryMethod,
			Activate:       &isActivated,
		})

		if err != nil {
			return appErrors.NewInternalException("No se pudo activar la configuración MFA del usuario", "", err)
		}

		respData.Code = appcode.MfaActivateChallengeVerified
	}

	return nil
}
