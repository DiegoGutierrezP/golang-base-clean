package services

import (
	"encoding/json"
	"fmt"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/infrastructure/cache"
	"time"

	"github.com/google/uuid"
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

func (s *MfaChallengeService) GenerateChallengeId(userId int64) string {
	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", userId, challengeId)
	return challengeId
}

func (s *MfaChallengeService) ChallengeRedisKey(challengeId string) string {
	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	return redisKey
}

func (s *MfaChallengeService) Set(challengeId string, payload dtos.MfaChallengePayload) (time.Duration, error) {
	dataBytes, err := json.Marshal(payload)
	if err != nil {
		// return 0, appErrors.NewInternalException("No se pudo serializar el payload del desafío MFA", appcode.MfaChallengeSerializationFailed, err)
		return 0, fmt.Errorf("no se pudo serializar el payload del desafío MFA: %w", err)
	}

	key := s.ChallengeRedisKey(challengeId)

	if err := s.redisService.Set(key, string(dataBytes), s.otpTtl); err != nil {
		// return 0, appErrors.NewInternalException("No se pudo guardar el desafío MFA en Redis", appcode.MfaChallengeRedisSetFailed, err)
		return 0, fmt.Errorf("no se pudo guardar el desafío MFA en Redis: %w", err)
	}
	return s.otpTtl, nil
}

func (s *MfaChallengeService) SetWithTtl(challengeId string, payload dtos.MfaChallengePayload, ttl time.Duration) (time.Duration, error) {
	dataBytes, err := json.Marshal(payload)
	if err != nil {
		// return 0, appErrors.NewInternalException("No se pudo serializar el payload del desafío MFA", appcode.MfaChallengeSerializationFailed, err)
		return 0, fmt.Errorf("no se pudo serializar el payload del desafío MFA: %w", err)
	}

	key := s.ChallengeRedisKey(challengeId)

	if err := s.redisService.Set(key, string(dataBytes), ttl); err != nil {
		// return 0, appErrors.NewInternalException("No se pudo guardar el desafío MFA en Redis", appcode.MfaChallengeRedisSetFailed, err)
		return 0, fmt.Errorf("no se pudo guardar el desafío MFA en Redis: %w", err)
	}
	return ttl, nil
}

func (s *MfaChallengeService) Get(challengeId string) (*dtos.MfaChallengePayload, error) {
	key := s.ChallengeRedisKey(challengeId)

	redisValue, err := s.redisService.Get(key)

	if err != nil {
		// return nil, appErrors.NewBadRequestException("No se encontró el desafío MFA en Redis o la clave es inválida", appcode.MfaChallengeRedisGetFailed, err)
		return nil, fmt.Errorf("no se encontró el desafío MFA en Redis o la clave es inválida: %w", err)
	}

	var payload dtos.MfaChallengePayload
	err = json.Unmarshal([]byte(redisValue), &payload)

	if err != nil {
		// return nil, appErrors.NewBadRequestException("El contenido del desafío MFA es inválido o está corrupto", appcode.MfaChallengeDeserializationFailed, err)
		return nil, fmt.Errorf("el contenido del desafío MFA es inválido o está corrupto: %w", err)
	}

	return &payload, nil
}

func (s *MfaChallengeService) Delete(challengeId string) error {
	key := s.ChallengeRedisKey(challengeId)

	if err := s.redisService.Delete(key); err != nil {
		// return appErrors.NewBadRequestException("No se pudo eliminar el desafío MFA en Redis", appcode.MfaChallengeRedisDeleteFailed, err)
		return fmt.Errorf("no se pudo eliminar el desafío MFA en Redis: %w", err)
	}

	return nil
}

func (s *MfaChallengeService) Send(method constants.MfaDeliveryMethod, destination string, code string) error {
	switch method {
	case constants.MfaDeliveryMethodSMS:
		_, err := s.intermaxService.SendSms(destination, code)
		if err != nil {
			// return appErrors.NewInternalException(
			// 	"No se pudo enviar el código MFA por SMS",
			// 	appcode.MfaChallengeSmsSendFailed,
			// 	err,
			// )
			return fmt.Errorf("no se pudo enviar el código MFA por SMS: %w", err)

		}
	case constants.MfaDeliveryMethodEmail:
		subject := "Código de verificación"
		variables := map[string]string{
			"Code": code,
			"Name": "Donatelo",
		}
		if err := s.mailService.SendMail([]string{destination}, subject, "otp_verification.html", variables, ""); err != nil {
			// return appErrors.NewInternalException(
			// 	"No se pudo enviar el código MFA por email",
			// 	appcode.MfaChallengeEmailSendFailed,
			// 	err,
			// )
			return fmt.Errorf("no se pudo enviar el código MFA por email: %w", err)

		}
	default:
		// return appErrors.NewBadRequestException(
		// 	"Método de envío MFA inválido",
		// 	appcode.MfaChallengeInvalidMethod,
		// 	nil,
		// )
		return fmt.Errorf("método de envío MFA inválido: %w", nil)
	}

	return nil
}
