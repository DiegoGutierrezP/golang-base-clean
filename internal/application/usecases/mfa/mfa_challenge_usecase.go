package mfa

import (
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type MfaChallengeUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	mfaChallengeService *services.MfaChallengeService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaChallengeUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaChallengeService *services.MfaChallengeService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaChallengeUseCase {
	return &MfaChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		mfaChallengeService: mfaChallengeService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaChallengeUseCase) Execute(rq *requests.MfaChallengeRequest) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {

	var response responses.UseCaseBaseResponse[dtos.MfaChallengeDto]

	challenge, err := uc.mfaChallengeService.Get(rq.ChallengeId)
	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid challenge", "", err)
	}

	if challenge.OtpHash != nil {
		return nil, appErrors.NewBadRequestException("ChallengeId ha sido usado", "", err)
	}

	user, err := uc.userRepository.FindById(challenge.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	if user.TwoFAMethod == "" {
		return nil, appErrors.NewBadRequestException("Metodo 2FA no configurado", "", nil)
	}

	calimacoResponse, err := uc.calimacoGateway.ValidateSession(challenge.CalimacoSession)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	otpCode, otpHash, err := utils.GenerateOtpCode(user.TwoFASecret)
	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el código otp", "", err)
	}

	fmt.Println("otp: " + otpCode)

	destination, err := uc.retrieveDestination(user.TwoFAMethod, calimacoResponse.User)
	if err != nil {
		return nil, err
	}

	// update challenge
	challenge.OtpHash = &otpHash
	challenge.DeliveryDestination = &destination
	challenge.DeliveryMethod = &user.TwoFAMethod
	challenge.UpdatedAt = time.Now().UTC()

	challengeTtl, err := uc.mfaChallengeService.Set(rq.ChallengeId, *challenge)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al registrar el challenge", "", err)
	}

	//send otp code (email, sms)
	if err := uc.mfaChallengeService.Send(user.TwoFAMethod, destination, otpCode); err != nil {
		return nil, appErrors.NewInternalException("Error al enviar el OTP", "", err)
	}

	// background
	go uc.registerChallenge(*challenge, challengeTtl)

	response.Code = appcode.MfaChallengeCreated
	response.Data = dtos.MfaChallengeDto{
		ChallengeId:    rq.ChallengeId,
		DeliveryMethod: user.TwoFAMethod,
		Destination:    destination,
		Ttl:            int(challengeTtl.Seconds()),
	}

	return &response, nil

}

func (uc *MfaChallengeUseCase) registerChallenge(payload dtos.MfaChallengePayload, challengeTtl time.Duration) {
	now := time.Now().UTC()
	challengeEntity := &entities.Challenge{
		UserID:              payload.UserId,
		ChallengeID:         payload.ChallengeId,
		DeliveryMethod:      payload.DeliveryMethod,
		DeliveryDestination: payload.DeliveryDestination,
		Type:                payload.Type,
		OtpHash:             payload.OtpHash,
		Status:              0,
		ExpiresAt:           now.Add(challengeTtl),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := uc.challengeRepository.Create(challengeEntity); err != nil {
		fmt.Println("Error al insertar el challenge entity en la db")
	}
}

func (uc *MfaChallengeUseCase) retrieveDestination(method twofamethod.TwofaMethod, userCalimaco dtos.CalimacoUser) (string, error) {
	var destination string
	switch method {
	case twofamethod.SMS:
		destination = userCalimaco.Mobile
	case twofamethod.Email:
		destination = userCalimaco.Email
	default:
		return "", appErrors.NewBadRequestException("Metodo 2FA inválido", "", nil)
	}

	return destination, nil
}
