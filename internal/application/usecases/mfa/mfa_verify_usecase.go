package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
)

type MfaVerifyUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	tokenSignerService  *services.TokenSignerService
	mfaChallengeService *services.MfaChallengeService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaVerifyUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	tokenSignerService *services.TokenSignerService,
	mfaChallengeService *services.MfaChallengeService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaVerifyUseCase {
	return &MfaVerifyUseCase{
		calimacoGateway:     calimacoGateway,
		tokenSignerService:  tokenSignerService,
		mfaChallengeService: mfaChallengeService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaVerifyUseCase) Execute(rq *requests.MfaVerifyRequest) (*responses.UseCaseBaseResponse[any], error) {
	challenge, err := uc.mfaChallengeService.Get(rq.ChallengeId)
	if err != nil {
		return nil, err
	}

	user, err := uc.userRepository.FindById(challenge.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	isOk := utils.VerifyOTP(rq.Otp, *challenge.OtpHash, []byte(user.TwoFASecret))

	if !isOk {
		return nil, appErrors.NewUnauthorizedException("Invalid OTP", "", nil)
	}

	uc.mfaChallengeService.Delete(rq.ChallengeId)

	go uc.challengeRepository.MarkChallengeVerified(rq.ChallengeId)

	var respData responses.UseCaseBaseResponse[any]
	if err := uc.handleChallengeType(&respData, challenge); err != nil {
		return nil, err
	}

	return &respData, nil
}

func (uc *MfaVerifyUseCase) handleChallengeType(respData *responses.UseCaseBaseResponse[any], payload *dtos.MfaChallengePayload) error {
	// challenge type
	switch payload.Type {
	// en caso de que el tipo de challenge sea AUTHENTICATION se duelve la data del usuario como parte del login
	case challengetype.Login:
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

		accessToken, err := uc.tokenSignerService.GenerateAccessToken(dtos.AuthTokenPayload{
			UserId:     payload.UserId,
			CalimacoId: payload.CalimacoId,
			Email:      calimacoUser.Email,
			Phone:      calimacoUser.Mobile,
		})

		if err != nil {
			return err
		}

		respData.Code = appcode.AuthOtpValid
		respData.Data = dtos.AuthLoginDto{
			AccessToken:     accessToken,
			CalimacoSession: payload.CalimacoSession,
			DeviceId:        "uuid-123",
			CalimacoUser:    calimacoUser,
		}

	// en caso de que el tipo de challenge sea AUTHORIZATION se debe generar un token JWT para acceder a los recursos protegidos
	case challengetype.Authorization:

		mfaToken, err := uc.tokenSignerService.GenerateMfaToken(dtos.MfaTokenPayload{
			UserId:      payload.UserId,
			CalimacoId:  payload.CalimacoId,
			ChallengeId: payload.ChallengeId,
		})

		if err != nil {
			return appErrors.NewInternalException("Error al generar el token", "", err)
		}

		// respData.Code = appcode.MfaVerified
		respData.Data = dtos.MfaVerifyResponseDto{
			MfaToken: mfaToken,
		}

	case challengetype.ActivateTwoFA:
		err := uc.userRepository.UpdateTwoFAMethod(payload.UserId, &requests.MfaActivatedRequest{
			TwofaMethod:   *payload.DeliveryMethod,
			TwofaActivate: true,
		})

		if err != nil {
			return appErrors.NewInternalException("Error al configurar la activación del 2FA", "", err)
		}
	}

	return nil
}
