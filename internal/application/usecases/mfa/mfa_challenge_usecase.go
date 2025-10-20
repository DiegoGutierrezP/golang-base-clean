package mfa

import (
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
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
	tokenSignerService  *services.TokenSignerService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
}

func NewMfaChallengeUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaChallengeService *services.MfaChallengeService,
	tokenSignerService *services.TokenSignerService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
) *MfaChallengeUseCase {
	return &MfaChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		mfaChallengeService: mfaChallengeService,
		tokenSignerService:  tokenSignerService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
	}
}

func (uc *MfaChallengeUseCase) Execute(
	rq requests.MfaChallengeRequest,
	calimacoSession *string,
	accessToken *string,
) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {

	user, userDestinations, err := uc.validateSource(rq.MfaSession, calimacoSession, accessToken)

	if err != nil {
		return nil, err
	}

	// si no se envia el metodo de entrega , tomamos el metodo de entrega configurado del usuario
	var deliveryMethod = user.TwoFAMethod
	if rq.DeliveryMethod != "" {
		deliveryMethod = rq.DeliveryMethod
	}

	if deliveryMethod == "" {
		return nil, appErrors.NewBadRequestException("Metodo de envio no especificado", "", nil)
	}

	destination, ok := userDestinations[deliveryMethod]

	if !ok {
		return nil, appErrors.NewBadRequestException("Destino inválido", "", nil)
	}

	otpCode, otpHash, err := utils.GenerateOtpCode(user.TwoFASecret)
	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el código otp", "", err)
	}

	fmt.Println("otp: " + otpCode)

	challengeId := utils.GenerateChallengeId(user.ID)

	// create new challenge
	now := time.Now().UTC()
	challengePayload := dtos.MfaChallengePayload{
		ChallengeId:         challengeId,
		UserId:              user.ID,
		CalimacoId:          user.CalimacoID,
		CalimacoSession:     *calimacoSession,
		DeliveryMethod:      &deliveryMethod,
		DeliveryDestination: &destination,
		Type:                rq.Type,
		OtpHash:             &otpHash,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	challengeTtl, err := uc.mfaChallengeService.Set(challengeId, challengePayload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al registrar el challenge", "", err)
	}

	//send otp code (email, sms)
	if err := uc.mfaChallengeService.Send(deliveryMethod, destination, otpCode); err != nil {
		return nil, appErrors.NewInternalException("Error al enviar el OTP", "", err)
	}

	// background
	go uc.registerChallenge(challengePayload, challengeTtl)

	response := responses.UseCaseBaseResponse[dtos.MfaChallengeDto]{
		Code: "",
		Data: dtos.MfaChallengeDto{
			ChallengeId:    challengeId,
			DeliveryMethod: deliveryMethod,
			Destination:    destination,
			Ttl:            int(challengeTtl.Seconds()),
		},
	}

	return &response, nil

}

func (uc *MfaChallengeUseCase) validateSource(
	mfaSession string,
	calimacoSession *string,
	accessToken *string,
) (*entities.User, map[twofamethod.TwofaMethod]string, error) {
	if mfaSession != "" {
		payload, err := uc.tokenSignerService.ValidateMfaSession(mfaSession)

		if err != nil {
			return nil, nil, err
		}

		user, err := uc.userRepository.FindById(payload.UserId)

		if err != nil {
			return nil, nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[twofamethod.TwofaMethod]string{
			twofamethod.SMS:   payload.Phone,
			twofamethod.Email: payload.Email,
		}

		return user, destinations, nil
	} else if accessToken != nil {
		payload, err := uc.tokenSignerService.ValidateAccessToken(*accessToken)

		if err != nil {
			return nil, nil, err
		}

		user, err := uc.userRepository.FindById(payload.UserId)

		if err != nil {
			return nil, nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[twofamethod.TwofaMethod]string{
			twofamethod.SMS:   payload.Phone,
			twofamethod.Email: payload.Email,
		}

		return user, destinations, nil
	} else if calimacoSession != nil {
		calimacoResponse, err := uc.calimacoGateway.ValidateSession(*calimacoSession)

		if err != nil {
			return nil, nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
		}

		if !calimacoResponse.IsSuccess() {
			return nil, nil, calimacoResponse.Error()
		}

		user, err := uc.userRepository.FindByCalimacoId(calimacoResponse.User.UserID)

		if err != nil {
			return nil, nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[twofamethod.TwofaMethod]string{
			twofamethod.SMS:   calimacoResponse.User.Mobile,
			twofamethod.Email: calimacoResponse.User.Email,
		}

		return user, destinations, nil
	} else {
		return nil, nil, appErrors.NewBadRequestException("Authorizacion denegada", "", nil)
	}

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
