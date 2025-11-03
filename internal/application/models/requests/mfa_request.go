package requests

import (
	"msa-auth-mfa/internal/domain/constants"
)

type (
	MfaGenerateChallengeRequest struct {
		Type           constants.ChallengeType     `json:"type" binding:"required,mfa_challenge_type"`
		DeliveryMethod constants.MfaDeliveryMethod `json:"deliveryMethod" binding:"omitempty,mfa_delivery_method"`
		IdToken        string                      `json:"idToken"`

		DeviceId          string `json:"-"` // this should not comes from request body
		DeviceFingerprint string `json:"-"` // this should not comes from request body
		CalimacoSession   string `json:"-"` // this should not comes from request
		AccessToken       string `json:"-"` // this should not comes from request
	}

	MfaVerifyChallengeRequest struct {
		ChallengeId string `json:"challengeId" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`

		DeviceId string `json:"-"` // this should not comes from request body
	}

	MfaConfigurationRequest struct {
		Activate          bool                         `json:"activate" binding:"required"`                            // requerido
		SuggestActivation *bool                        `json:"suggestActivation"`                                      // opcional
		DeliveryMethod    *constants.MfaDeliveryMethod `json:"deliveryMethod" binding:"omitempty,mfa_delivery_method"` // opcional

	}

	MfaDeviceTrustRequest struct {
		DeviceId string `json:"deviceId" binding:"required"`
		Trusted  bool   `json:"trusted" binding:"required"`
	}
)
