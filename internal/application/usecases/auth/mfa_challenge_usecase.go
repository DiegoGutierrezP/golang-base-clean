package auth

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
)

type MfaChallengeUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
	redisService    *cache.RedisCache
}

func NewMfaChallengeUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, redisService *cache.RedisCache) *MfaChallengeUseCase {
	return &MfaChallengeUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		redisService:    redisService,
	}
}

func (uc *MfaChallengeUseCase) Execute(rq *requests.AuthMfaChallengeRequest) (*responses.UseCaseBaseResponse[any], error) {
	company := "ATP"

	var response responses.UseCaseBaseResponse[any]

	redisKey := fmt.Sprintf("mfa:%v", rq.ChallengeId)
	redisValue, err := uc.redisService.Get(redisKey)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}

	var payload dtos.AuthLoginPayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid payload ", "", err)
	}

	if payload.OtpHash != nil {
		return nil, appErrors.NewBadRequestException("Invalid payload: challenge used", "", err)
	}

	user, err := uc.userRepository.FindById(payload.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	userData, err := uc.calimacoGateway.GetUserDetails(payload.CalimacoSession, company)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	otpCode, err := utils.GenerateOTP(6)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Error al generar el otp code", "", err)
	}

	otpHash := utils.HashOTP(otpCode, []byte(user.TwoFASecret))

	fmt.Println("otp: " + otpCode)

	//TODO: send otp code (email, sms)
	fmt.Printf("email: %v", userData.User.Email)
	fmt.Printf("mobile: %v", userData.User.Mobile)

	// actualizar challenge redis
	payload.OtpHash = &otpHash
	payload.UpdatedAt = time.Now().UTC()
	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	if err := uc.redisService.Set(redisKey, string(dataBytes), 300); err != nil {
		return nil, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}

	// result := map[string]any{
	// 	"otp_code":     otpCode,
	// 	"otp_hash":     otpHash,
	// 	"challenge_id": rq.ChallengeId,
	// }

	response.Data = dtos.AuthChallengeDto{ChallengeId: rq.ChallengeId}

	return &response, nil

}
