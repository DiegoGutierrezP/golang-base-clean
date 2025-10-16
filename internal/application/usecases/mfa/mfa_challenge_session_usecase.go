package mfa

import (
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type MfaChallengeSessionUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	mfaChallengeService *services.MfaChallengeService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaChallengeBySessionUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaChallengeService *services.MfaChallengeService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaChallengeSessionUseCase {
	return &MfaChallengeSessionUseCase{
		calimacoGateway:     calimacoGateway,
		mfaChallengeService: mfaChallengeService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaChallengeSessionUseCase) Execute(rq *requests.MfaChallengeRequest) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {
	var response responses.UseCaseBaseResponse[dtos.MfaChallengeDto]

	calimacoResponse, err := uc.calimacoGateway.ValidateSession(rq.CalimacoSession)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User

	user, err := uc.userRepository.FindByCalimacoId(calimacoUser.UserID)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	if user.TwoFAMethod == "" {
		return nil, appErrors.NewBadRequestException("Metodo 2FA no configurado", "", nil)
	}

	otpCode, otpHash, err := utils.GenerateOtpCode(user.TwoFASecret)
	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el código otp", "", err)
	}

	fmt.Println("otp: " + otpCode)

	destination, err := uc.retrieveDestination(user.TwoFAMethod, calimacoUser)
	if err != nil {
		return nil, err
	}

	challengeId := utils.GenerateChallengeId(user.ID)

	challengeType := challengetype.Authorization
	if rq.Type != "" {
		challengeType = rq.Type
	}

	// create new challenge
	now := time.Now().UTC()
	payload := dtos.MfaChallengePayload{
		ChallengeId:         challengeId,
		UserId:              user.ID,
		CalimacoId:          calimacoUser.UserID,
		CalimacoSession:     rq.CalimacoSession,
		DeliveryMethod:      &user.TwoFAMethod,
		DeliveryDestination: &destination,
		Type:                challengeType,
		OtpHash:             &otpHash,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	challengeTtl, err := uc.mfaChallengeService.Set(challengeId, payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al registrar el challenge", "", err)
	}

	//send otp code (email, sms)
	if err := uc.mfaChallengeService.Send(user.TwoFAMethod, destination, otpCode); err != nil {
		return nil, appErrors.NewInternalException("Error al enviar el OTP", "", err)
	}

	go uc.registerChallenge(payload, challengeTtl)

	response.Code = appcode.MfaChallengeCreated
	response.Data = dtos.MfaChallengeDto{
		ChallengeId:    challengeId,
		DeliveryMethod: user.TwoFAMethod,
		Destination:    destination,
		Ttl:            int(challengeTtl.Seconds()),
	}

	return &response, nil

}

func (uc *MfaChallengeSessionUseCase) registerChallenge(payload dtos.MfaChallengePayload, challengeTtl time.Duration) {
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

func (uc *MfaChallengeSessionUseCase) retrieveDestination(method twofamethod.TwofaMethod, userCalimaco dtos.CalimacoUser) (string, error) {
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
