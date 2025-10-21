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
)

type MfaVerifyChallengeUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaChallengeService *services.MfaChallengeService
	mfaDeviceService    *services.MfaDeviceService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaVerifyChallengeUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaChallengeService *services.MfaChallengeService,
	mfaDeviceService *services.MfaDeviceService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaVerifyChallengeUseCase {
	return &MfaVerifyChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaChallengeService: mfaChallengeService,
		mfaDeviceService:    mfaDeviceService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaVerifyChallengeUseCase) Execute(rq requests.MfaVerifyChallengeRequest, clientDeviceInfo *pkgdtos.ClientDeviceInfo) (*responses.UseCaseBaseResponse[any], error) {
	challenge, err := uc.mfaChallengeService.Get(rq.ChallengeId)
	if err != nil {
		return nil, err
	}

	user, err := uc.userRepository.FindById(challenge.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	isOk := utils.VerifyOTP(rq.Otp, *challenge.OtpHash, []byte(user.MfaSecret))

	if !isOk {
		return nil, appErrors.NewUnauthorizedException("Invalid OTP", "", nil)
	}

	uc.mfaChallengeService.Delete(rq.ChallengeId)

	var respData responses.UseCaseBaseResponse[any]
	if err := uc.handleChallengeType(&respData, challenge, clientDeviceInfo); err != nil {
		return nil, err
	}

	go uc.challengeRepository.MarkChallengeVerified(rq.ChallengeId)

	return &respData, nil
}

func (uc *MfaVerifyChallengeUseCase) handleChallengeType(
	respData *responses.UseCaseBaseResponse[any],
	payload *dtos.MfaChallengePayload,
	clientDeviceInfo *pkgdtos.ClientDeviceInfo,
) error {
	// challenge type
	switch payload.Type {
	// en caso de que el tipo de challenge sea AUTHENTICATION se duelve la data del usuario como parte del login
	case constants.ChallengeTypeLogin:
		calimacoResponse, err := uc.calimacoGateway.ValidateSession(payload.CalimacoSession)

		if err != nil {
			return appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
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
			return err
		}

		idToken, err := uc.tokenSignerService.GenerateIdToken(dtos.AuthIdTokenPayload{
			UserId:       payload.UserId,
			CalimacoUser: calimacoUser,
		})

		if err != nil {
			return err
		}

		if payload.DeviceId == "" {
			userDevice, err := uc.mfaDeviceService.GenerateDevice(payload.UserId, dtos.MfaGenerateDeviceDto{
				IP:             clientDeviceInfo.IP,
				UserAgent:      clientDeviceInfo.UserAgent,
				AcceptLanguage: clientDeviceInfo.AcceptLanguage,
				RulesetVersion: "v1",
			})

			if err != nil {
				return err
			}

			payload.DeviceId = userDevice.DeviceID
		} else {
			// TODO: validate deviceId belongs to the device's requester challenge
		}

		respData.Code = appcode.MfaLoginChallengeVerified
		respData.Data = responses.AuthLoginResponse{
			AccessToken:     accessToken,
			CalimacoSession: payload.CalimacoSession,
			DeviceId:        payload.DeviceId,
			IdToken:         idToken,
		}

	// en caso de que el tipo de challenge sea AUTHORIZATION se debe generar un token JWT para acceder a los recursos protegidos
	case constants.ChallengeTypeAuthorization:

		mfaToken, err := uc.tokenSignerService.GenerateMfaToken(dtos.MfaTokenPayload{
			UserId:      payload.UserId,
			CalimacoId:  payload.CalimacoId,
			ChallengeId: payload.ChallengeId,
		})

		if err != nil {
			return appErrors.NewInternalException("Error al generar el token", "", err)
		}

		respData.Code = appcode.MfaAuthorizationChallengeVerified
		respData.Data = responses.MfaVerifyResponse{
			MfaToken: mfaToken,
		}

	case constants.ChallengeTypeActivateMFA:
		err := uc.userRepository.UpdateMfaConfiguration(payload.UserId, &requests.MfaConfigurationRequest{
			DeliveryMethod: payload.DeliveryMethod,
			Activate:       true,
		})

		if err != nil {
			return appErrors.NewInternalException("Error al configurar la activación del MFA", "", err)
		}

		respData.Code = appcode.MfaActivateChallengeVerified
	}

	return nil
}
