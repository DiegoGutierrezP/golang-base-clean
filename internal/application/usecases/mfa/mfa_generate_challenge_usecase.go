package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"msa-auth-mfa/pkg/utils"
	"time"

	"go.uber.org/zap"
)

type MfaGenerateChallengeUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	mfaChallengeService *services.MfaChallengeService
	tokenSignerService  *services.TokenSignerService
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
	logger              *zap.Logger
}

func NewMfaGenerateChallengeUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	mfaChallengeService *services.MfaChallengeService,
	tokenSignerService *services.TokenSignerService,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
	logger *zap.Logger,
) *MfaGenerateChallengeUseCase {
	return &MfaGenerateChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		mfaChallengeService: mfaChallengeService,
		tokenSignerService:  tokenSignerService,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
		logger:              logger,
	}
}

func (uc *MfaGenerateChallengeUseCase) Execute(rq requests.MfaGenerateChallengeRequest) (
	*responses.MfaChallengeResponse,
	error,
) {
	uc.logger.Info(
		"MFA generate challenge execute started",
		zap.String("Type", string(rq.Type)),
		zap.String("ChallengeId", rq.ChallengeId),
		zap.String("DeliveryMethod", string(rq.DeliveryMethod)),
		zap.String("DeviceId", rq.DeviceId))

	var user entities.User
	userDestinations, err := uc.validateSource(&user, rq.IdToken, rq.CalimacoSession, rq.AccessToken)

	if err != nil {
		uc.logger.Error("No se pudo validar la fuente de autenticación del usuario", zap.Error(err))
		return nil, appErrors.NewInternalException("No se pudo validar la fuente de autenticación del usuario", appcode.MfaChallengeSourceValidationFailed, nil)
	}

	uc.logger.Info("Generacion de challenge por usuario", zap.Int64("UserId", user.ID))

	// si no se envia el metodo de entrega , tomamos el metodo de entrega configurado del usuario
	var deliveryMethod = user.MfaMethod
	if rq.DeliveryMethod != "" {
		deliveryMethod = rq.DeliveryMethod
	}

	if deliveryMethod == "" {
		uc.logger.Warn("No se especificó el método de entrega MFA", zap.Int64("UserId", user.ID))
		return nil, appErrors.NewBadRequestException("No se especificó el método de entrega MFA", appcode.MfaChallengeMissingMethod, nil)
	}

	destination, ok := userDestinations[deliveryMethod]

	if !ok {
		uc.logger.Warn("No se encontró un destino válido para el método de entrega MFA", zap.Int64("UserId", user.ID))
		return nil, appErrors.NewBadRequestException("No se encontró un destino válido para el método de entrega MFA", appcode.MfaChallengeInvalidDestination, nil)
	}

	uc.logger.Info("Challenge destination",
		zap.Int64("UserId", user.ID),
		zap.String("DeliveryMethod", string(deliveryMethod)),
		zap.String("Destination", destination))

	otpCode, err := utils.GenerateOTP(6)

	if err != nil {
		uc.logger.Error("No se pudo generar el código OTP", zap.Int64("UserId", user.ID))
		return nil, appErrors.NewBadRequestException("No se pudo generar el código OTP", appcode.MfaChallengeOtpGenerationFailed, err)
	}

	otpHash := utils.HashOTP(otpCode, []byte(user.MfaSecret))

	uc.logger.Info("OTP",
		zap.Int64("UserId", user.ID),
		zap.String("code", otpCode),
		zap.String("hash", otpHash))

	now := time.Now().UTC()

	var challengePayload *dtos.MfaChallengePayload
	challengeId := rq.ChallengeId

	if challengeId != "" {
		challengePayload, err = uc.mfaChallengeService.Get(rq.ChallengeId)

		if err != nil {
			uc.logger.Error("No se pudo obtener el desafío MFA",
				zap.Int64("UserId", user.ID),
				zap.String("ChallengeId", rq.ChallengeId),
				zap.Error(err))

			return nil, appErrors.NewBadRequestException(
				"No se pudo obtener el desafío MFA",
				appcode.MfaChallengeNotFound,
				err,
			)
		}

		challengePayload.DeliveryMethod = deliveryMethod
		challengePayload.DeliveryDestination = destination
		challengePayload.OtpHash = otpHash
		challengePayload.DeviceId = rq.DeviceId
		challengePayload.UpdatedAt = now
	} else {
		challengeId = uc.mfaChallengeService.GenerateChallengeId(user.ID)

		// create new challenge
		challengePayload = &dtos.MfaChallengePayload{
			ChallengeId:         challengeId,
			Type:                rq.Type,
			UserId:              user.ID,
			CalimacoId:          user.CalimacoID,
			CalimacoSession:     rq.CalimacoSession,
			DeliveryMethod:      deliveryMethod,
			DeliveryDestination: destination,
			OtpHash:             otpHash,
			DeviceId:            rq.DeviceId,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
	}

	challengeTtl, err := uc.mfaChallengeService.Set(challengeId, *challengePayload)
	if err != nil {
		uc.logger.Error("No se pudo registrar el desafío MFA en Redis", zap.Int64("UserId", user.ID), zap.Error(err))
		return nil, appErrors.NewInternalException("No se pudo registrar el desafío MFA en Redis", appcode.MfaChallengeRedisSetFailed, err)
	}

	//send otp code (email, sms)
	if err := uc.mfaChallengeService.Send(deliveryMethod, destination, otpCode); err != nil {
		uc.logger.Error("No se pudo enviar el código OTP", zap.Int64("UserId", user.ID), zap.Error(err))
		return nil, appErrors.NewInternalException("No se pudo enviar el código OTP", appcode.MfaChallengeSendFailed, err)
	}

	// background
	go uc.registerChallenge(*challengePayload, challengeTtl)

	var destinationMasked string
	switch deliveryMethod {
	case constants.MfaDeliveryMethodSMS:
		destinationMasked = utils.MaskPhone(destination)
	case constants.MfaDeliveryMethodEmail:
		destinationMasked = utils.MaskEmail(destination)
	}

	return &responses.MfaChallengeResponse{
		ChallengeId:    challengeId,
		DeliveryMethod: deliveryMethod,
		Destination:    destinationMasked,
		Ttl:            int(challengeTtl.Seconds()),
	}, nil

}

func (uc *MfaGenerateChallengeUseCase) validateSource(
	user *entities.User,
	idToken string,
	calimacoSession string,
	accessToken string,
) (
	map[constants.MfaDeliveryMethod]string,
	error,
) {
	switch {
	case idToken != "":
		payload, err := uc.tokenSignerService.ValidateIdToken(idToken)

		if err != nil {
			return nil, err
		}

		userEntity, err := uc.userRepository.FindById(payload.UserId)

		if err != nil {
			return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[constants.MfaDeliveryMethod]string{
			constants.MfaDeliveryMethodSMS:   payload.CalimacoUser.Mobile,
			constants.MfaDeliveryMethodEmail: payload.CalimacoUser.Email,
		}

		*user = *userEntity
		return destinations, nil
	case accessToken != "":
		payload, err := uc.tokenSignerService.ValidateAccessToken(accessToken)

		if err != nil {
			return nil, err
		}

		userEntity, err := uc.userRepository.FindById(payload.UserId)

		if err != nil {
			return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[constants.MfaDeliveryMethod]string{
			constants.MfaDeliveryMethodSMS:   payload.Phone,
			constants.MfaDeliveryMethodEmail: payload.Email,
		}

		*user = *userEntity
		return destinations, nil
	case calimacoSession != "":
		calimacoResponse, err := uc.calimacoGateway.ValidateSession(calimacoSession)

		if err != nil {
			return nil, appErrors.NewInternalException("Error al llamar la api calimaco ", "", err)
		}

		if !calimacoResponse.IsSuccess() {
			return nil, calimacoResponse.Error()
		}

		userEntity, err := uc.userRepository.FindByCalimacoId(calimacoResponse.User.UserID)

		if err != nil {
			return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		if user == nil {
			return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
		}

		destinations := map[constants.MfaDeliveryMethod]string{
			constants.MfaDeliveryMethodSMS:   calimacoResponse.User.Mobile,
			constants.MfaDeliveryMethodEmail: calimacoResponse.User.Email,
		}

		*user = *userEntity
		return destinations, nil
	default:
		return nil, appErrors.NewBadRequestException("Authorizacion denegada", "", nil)

	}
}

func (uc *MfaGenerateChallengeUseCase) registerChallenge(
	payload dtos.MfaChallengePayload,
	challengeTtl time.Duration,
) {
	now := time.Now().UTC()
	challengeEntity := &entities.Challenge{
		UserID:              payload.UserId,
		ChallengeID:         payload.ChallengeId,
		DeliveryMethod:      payload.DeliveryMethod,
		DeliveryDestination: payload.DeliveryDestination,
		Type:                payload.Type,
		OtpHash:             payload.OtpHash,
		DeviceId:            &payload.DeviceId,
		Status:              constants.ChallengeStatusPending,
		ExpiresAt:           now.Add(challengeTtl),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := uc.challengeRepository.Create(challengeEntity); err != nil {
		uc.logger.Error("Error al insertar el challenge entity en la db")
	}
}
