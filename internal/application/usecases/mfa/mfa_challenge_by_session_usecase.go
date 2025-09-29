package mfa

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"

	"github.com/google/uuid"
)

type MfaChallengeBySessionUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
	redisService    *cache.RedisCache
	company         string
}

func NewMfaChallengeBySessionUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, redisService *cache.RedisCache) *MfaChallengeBySessionUseCase {
	return &MfaChallengeBySessionUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		redisService:    redisService,
		company:         "ATP",
	}
}

func (uc *MfaChallengeBySessionUseCase) Execute(rq *requests.MfaChallengeSessionRequest) (*responses.UseCaseBaseResponse[dtos.MfaChallengeDto], error) {
	var response responses.UseCaseBaseResponse[dtos.MfaChallengeDto]

	calimacoUserDetails, err := uc.calimacoGateway.GetUserDetails(rq.CalimacoSession, uc.company)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	calimacoUser := calimacoUserDetails.User

	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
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

	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", user.ID, challengeId)

	//TODO: send otp code (email, sms)

	// create new challenge
	now := time.Now().UTC()
	payload := dtos.MfaChallengePayload{
		UserId:          int(user.ID),
		CalimacoId:      calimacoUser.UserID,
		CalimacoSession: calimacoUser.Session,
		OtpHash:         &otpHash,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	const ttlSeconds int = 300

	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	if err := uc.redisService.Set(redisKey, string(dataBytes), ttlSeconds); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	response.Data = dtos.MfaChallengeDto{
		ChallengeId:    challengeId,
		DeliveryMethod: user.TwoFAMethod,
		Destination:    destination,
		Ttl:            ttlSeconds,
	}

	return &response, nil

}

func (uc *MfaChallengeBySessionUseCase) retrieveDestination(twofaMethod string, userCalimaco dtos.CalimacoLoginUser) (string, error) {
	var destination string
	switch twofaMethod {
	case "sms":
		destination = userCalimaco.Mobile
	case "email":
		destination = userCalimaco.Email
	default:
		return "", appErrors.NewBadRequestException("Metodo 2FA inválido", "", nil)
	}

	return destination, nil
}
