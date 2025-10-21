package services

import (
	"encoding/json"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type MfaChallengeService struct {
	redisService    *cache.RedisCache
	intermaxService *IntermaxService
	mailService     *MailService
	otpTtl          time.Duration
}

func NewMfaChallengeService(
	redisService *cache.RedisCache,
	intermaxService *IntermaxService,
	mailService *MailService,
	config *config.Config,
) *MfaChallengeService {

	return &MfaChallengeService{
		redisService:    redisService,
		intermaxService: intermaxService,
		mailService:     mailService,
		otpTtl:          time.Duration(config.Mfa.OtpTtlSeconds) * time.Second,
	}
}

func (s *MfaChallengeService) Set(challengeId string, payload dtos.MfaChallengePayload) (time.Duration, error) {
	dataBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, appErrors.NewInternalException("Error al codificar la data ", "", err)
	}

	key := utils.ChallengeRedisKey(challengeId)

	if err := s.redisService.Set(key, string(dataBytes), s.otpTtl); err != nil {
		return 0, appErrors.NewInternalException("Error al insertar a redis ", "", err)
	}
	return s.otpTtl, nil
}

func (s *MfaChallengeService) Get(challengeId string) (*dtos.MfaChallengePayload, error) {
	key := utils.ChallengeRedisKey(challengeId)

	redisValue, err := s.redisService.Get(key)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}

	var payload dtos.MfaChallengePayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		return nil, appErrors.NewBadRequestException("Invalid payload", "", err)
	}

	return &payload, nil
}

func (s *MfaChallengeService) Delete(challengeId string) (*dtos.MfaChallengePayload, error) {
	key := utils.ChallengeRedisKey(challengeId)

	if err := s.redisService.Delete(key); err != nil {
		return nil, appErrors.NewBadRequestException("Invalid redis key", "", err)
	}
	return nil, nil
}

func (s *MfaChallengeService) Send(method constants.MfaDeliveryMethod, destination string, code string) error {
	switch method {
	case constants.MfaDeliveryMethodSMS:
		_, err := s.intermaxService.SendSms(destination, code)
		if err != nil {
			return err
		}
	case constants.MfaDeliveryMethodEmail:
		subject := "Código de verificación"
		variables := map[string]string{
			"Code": code,
			"Name": "Usuario sobrino",
		}
		if err := s.mailService.SendMail([]string{destination}, subject, "otp_verification.html", variables, ""); err != nil {
			return err
		}
	default:
		return appErrors.NewBadRequestException("Metodo de envio inválido", "", nil)
	}

	return nil
}
