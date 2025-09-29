package mfa

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type MfaChallengeUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
	redisService        *cache.RedisCache
	company             string
}

func NewMfaChallengeUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, challengeRepository *repositories.ChallengeRepository, redisService *cache.RedisCache) *MfaChallengeUseCase {
	return &MfaChallengeUseCase{
		calimacoGateway:     calimacoGateway,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
		redisService:        redisService,
		company:             "ATP",
	}
}

func (uc *MfaChallengeUseCase) Execute(rq *requests.MfaChallengeRequest) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {

	var response responses.UseCaseBaseResponse[dtos.MfaChallengeDto]

	redisKey := fmt.Sprintf("mfa:%v", rq.ChallengeId)
	redisValue, err := uc.redisService.Get(redisKey)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}

	var payload dtos.MfaChallengePayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Payload inválido", "", err)
	}

	if payload.OtpHash != nil {
		return nil, appErrors.NewBadRequestException("ChallengeId ha sido usado", "", err)
	}

	user, err := uc.userRepository.FindById(payload.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	userData, err := uc.calimacoGateway.GetUserDetails(payload.CalimacoSession, uc.company)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	otpCode, err := utils.GenerateOTP(6)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el código otp", "", err)
	}

	otpHash := utils.HashOTP(otpCode, []byte(user.TwoFASecret))

	fmt.Println("otp: " + otpCode)

	destination, err := uc.retrieveDestination(user.TwoFAMethod, userData.User)
	if err != nil {
		return nil, err
	}

	//TODO: send otp code (email, sms)

	// actualizar challenge redis
	payload.OtpHash = &otpHash
	payload.DeliveryDestination = &destination
	payload.DeliveryMethod = &user.TwoFAMethod
	payload.UpdatedAt = time.Now().UTC()

	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	// TODO: retrieve it from rule engine
	const ttlSeconds int = 300

	if err := uc.redisService.Set(redisKey, string(dataBytes), ttlSeconds); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	uc.registerChallenge(rq.ChallengeId, payload, ttlSeconds)

	response.Data = dtos.MfaChallengeDto{
		ChallengeId:    rq.ChallengeId,
		DeliveryMethod: string(user.TwoFAMethod),
		Destination:    destination,
		Ttl:            ttlSeconds,
	}

	return &response, nil

}

func (uc *MfaChallengeUseCase) registerChallenge(challengeId string, payload dtos.MfaChallengePayload, ttl int) {
	now := time.Now().UTC()
	challengeEntity := &entities.Challenge{
		UserID:              int64(payload.UserId),
		ChallengeID:         challengeId,
		DeliveryMethod:      payload.DeliveryMethod,
		DeliveryDestination: payload.DeliveryDestination,
		Type:                payload.Type,
		OtpHash:             payload.OtpHash,
		Status:              0,
		ExpiresAt:           now.Add(time.Duration(ttl) * time.Second),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := uc.challengeRepository.Create(challengeEntity); err != nil {
		fmt.Println("Error al insertar el challenge entity en la db")
	}
}

func (uc *MfaChallengeUseCase) retrieveDestination(method twofamethod.TwofaMethod, userCalimaco dtos.CalimacoLoginUser) (string, error) {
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
