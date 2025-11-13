package requests

import (
	"msa-auth-mfa/internal/domain/constants"
)

type (
	// MfaGenerateChallengeRequest representa la solicitud para generar un desafío MFA
	// @Description Contiene el tipo de desafío y método de entrega
	MfaGenerateChallengeRequest struct {
		// Tipo de desafío MFA (valores posibles: LOGIN, ACTIVATE_MFA, AUTHORIZATION)
		Type constants.ChallengeType `json:"type" binding:"required,mfa_challenge_type" example:"otp"`
		// Método de entrega (valores posibles: sms, email)
		DeliveryMethod constants.MfaDeliveryMethod `json:"deliveryMethod" binding:"required,mfa_delivery_method" example:"sms"`
		// Token de identidad del usuario
		IdToken string `json:"idToken" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
		// ID del desafío previo (si aplica)
		ChallengeId string `json:"challengeId,omitempty" example:"challenge-12345"`

		DeviceId        string `json:"-"` // this should not comes from request body
		CalimacoSession string `json:"-"` // this should not comes from request
		AccessToken     string `json:"-"` // this should not comes from request
	}

	// MfaVerifyChallengeRequest representa la solicitud para verificar un desafío MFA
	// @Description Contiene el ID del desafío y el código OTP para validación
	MfaVerifyChallengeRequest struct {
		// ID del desafío previo generado
		ChallengeId string `json:"challengeId" binding:"required" example:"challenge-12345"`
		// Código OTP de 6 dígitos
		Otp string `json:"otp" binding:"required,len=6" example:"123456"`

		DeviceId string `json:"-"` // this should not comes from request body
	}

	// MfaConfigurationRequest representa la solicitud para configurar MFA
	// @Description Permite activar o sugerir la activación del MFA y definir el método de entrega
	MfaConfigurationRequest struct {
		// Indica si se debe activar MFA (true/false)
		Activate *bool `json:"activate" binding:"required" example:"true"`
		// Indica si se debe sugerir la activación (true/false)
		SuggestActivation *bool `json:"suggestActivation,omitempty" example:"false"`
		// Método de entrega para MFA (ej: sms, email)
		DeliveryMethod *constants.MfaDeliveryMethod `json:"deliveryMethod,omitempty" example:"sms"`
	}

	// MfaDeviceTrustRequest representa la solicitud para marcar un dispositivo como confiable
	// @Description Permite registrar o actualizar el estado de confianza de un dispositivo
	MfaDeviceTrustRequest struct {
		// Identificador único del dispositivo
		DeviceId string `json:"deviceId" binding:"required" example:"device-12345"`
		// Indica si el dispositivo debe ser confiable (true/false)
		Trusted *bool `json:"trusted" binding:"required" example:"true"`
	}
)
