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
	mfaService          *services.MfaService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaVerifyUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaService *services.MfaService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaVerifyUseCase {
	return &MfaVerifyUseCase{
		calimacoGateway:     calimacoGateway,
		mfaService:          mfaService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaVerifyUseCase) Execute(rq *requests.MfaVerifyRequest) (*responses.UseCaseBaseResponse[any], error) {
	challenge, err := uc.mfaService.GetChallenge(rq.ChallengeId)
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

	uc.mfaService.DeleteChallenge(rq.ChallengeId)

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
	case challengetype.Authentication:
		calimacoResponse, err := uc.calimacoGateway.GetUserDetails(payload.CalimacoSession)

		if err != nil {
			return appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if !calimacoResponse.IsSuccess() {
			return calimacoResponse.Error()
		}

		// agregar la session generada en el login
		calimacoResponse.User.Session = payload.CalimacoSession

		respData.Code = appcode.AuthOtpValid
		respData.Data = calimacoResponse

	// en caso de que el tipo de challenge sea AUTHORIZATION se debe generar un token JWT para acceder a los recursos protegidos
	case challengetype.Authorization:

		claims := dtos.MfaTokenPayload{
			UserId:          payload.UserId,
			CalimacoId:      payload.CalimacoId,
			CalimacoSession: payload.CalimacoSession,
		}

		mfaAuthorizationToken, err := uc.mfaService.GenerateToken(claims)
		if err != nil {
			return appErrors.NewInternalException("Error al generar el token", "", err)
		}

		respData.Code = appcode.MfaVerified
		respData.Data = map[string]string{
			"mfaAuthorizationToken": mfaAuthorizationToken,
		}
	}

	return nil
}
