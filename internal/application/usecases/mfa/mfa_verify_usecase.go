package mfa

import (
	"encoding/json"
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
)

type MfaVerifyUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
	redisService    *cache.RedisCache
	company         string
}

func NewMfaVerifyUseCase(calimacoGateway *gateways.CalimacoGateway, userRepository *repositories.UserRepository, redisService *cache.RedisCache) *MfaVerifyUseCase {
	return &MfaVerifyUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		redisService:    redisService,
		company:         "ATP",
	}
}

func (uc *MfaVerifyUseCase) Execute(rq *requests.MfaVerifyRequest) (*responses.UseCaseBaseResponse[any], error) {

	redisKey := fmt.Sprintf("mfa:%v", rq.ChallengeId)
	redisValue, err := uc.redisService.Get(redisKey)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}

	var payload dtos.MfaChallengePayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid payload", "", err)
	}

	user, err := uc.userRepository.FindById(payload.UserId)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	isOk := utils.VerifyOTP(rq.Otp, *payload.OtpHash, []byte(user.TwoFASecret))

	if !isOk {
		return nil, appErrors.NewUnauthorizedException("Invalid OTP", "", nil)
	}

	var respData any = nil
	if err := uc.getDataResponse(&respData, payload); err != nil {
		return nil, err
	}

	uc.redisService.Delete(redisKey)

	return &responses.UseCaseBaseResponse[any]{
		Code: appcode.AuthOtpValid,
		Data: respData,
	}, nil
}

func (uc *MfaVerifyUseCase) getDataResponse(respData *any, payload dtos.MfaChallengePayload) error {
	// tipo de respuesta segun el challenge type
	switch payload.Type {
	case challengetype.Authentication:
		userData, err := uc.calimacoGateway.GetUserDetails(payload.CalimacoSession, uc.company)

		if err != nil {
			return appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
		}

		// agregar la session generada en el login
		userData.User.Session = payload.CalimacoSession
		*respData = userData
	}

	return nil
}
