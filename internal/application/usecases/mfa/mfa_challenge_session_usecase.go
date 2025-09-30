package mfa

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"

	"github.com/google/uuid"
)

type MfaChallengeSessionUseCase struct {
	calimacoGateway     *gateways.CalimacoGateway
	userRepository      *repositories.UserRepository
	challengeRepository *repositories.ChallengeRepository
	redisService        *cache.RedisCache
	otpTtlSeconds       int
}

func NewMfaChallengeBySessionUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	userRepository *repositories.UserRepository,
	challengeRepository *repositories.ChallengeRepository,
	redisService *cache.RedisCache,
	config *config.Config,
) *MfaChallengeSessionUseCase {
	return &MfaChallengeSessionUseCase{
		calimacoGateway:     calimacoGateway,
		userRepository:      userRepository,
		challengeRepository: challengeRepository,
		redisService:        redisService,
		otpTtlSeconds:       config.Otp.TtlSeconds,
	}
}

func (uc *MfaChallengeSessionUseCase) Execute(rq *requests.MfaChallengeRequest) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {
	var response responses.UseCaseBaseResponse[dtos.MfaChallengeDto]

	calimacoResponse, err := uc.calimacoGateway.GetUserDetails(rq.CalimacoSession)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return nil, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User

	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	if user.TwoFAMethod == "" {
		return nil, appErrors.NewBadRequestException("Metodo 2FA no configurado", "", nil)
	}

	otpCode, err := utils.GenerateOTP(6)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el código otp", "", err)
	}

	otpHash := utils.HashOTP(otpCode, []byte(user.TwoFASecret))

	fmt.Println("otp: " + otpCode)

	destination, err := uc.retrieveDestination(user.TwoFAMethod, calimacoUser)
	if err != nil {
		return nil, err
	}

	//TODO: send otp code (email, sms)

	// create new challenge
	now := time.Now().UTC()
	payload := dtos.MfaChallengePayload{
		UserId:              int(user.ID),
		CalimacoId:          calimacoUser.UserID,
		CalimacoSession:     calimacoUser.Session,
		DeliveryMethod:      &user.TwoFAMethod,
		DeliveryDestination: &destination,
		Type:                challengetype.Authorization,
		OtpHash:             &otpHash,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", user.ID, challengeId)

	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	if err := uc.redisService.Set(redisKey, string(dataBytes), uc.otpTtlSeconds); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	uc.registerChallenge(challengeId, payload, uc.otpTtlSeconds)

	response.Data = dtos.MfaChallengeDto{
		ChallengeId:    challengeId,
		DeliveryMethod: string(user.TwoFAMethod),
		Destination:    destination,
		Ttl:            uc.otpTtlSeconds,
	}

	return &response, nil

}

func (uc *MfaChallengeSessionUseCase) registerChallenge(challengeId string, payload dtos.MfaChallengePayload, ttl int) {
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

func (uc *MfaChallengeSessionUseCase) retrieveDestination(method twofamethod.TwofaMethod, userCalimaco dtos.CalimacoLoginUser) (string, error) {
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
