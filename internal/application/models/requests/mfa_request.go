package requests

import (
	"msa-auth-mfa/internal/domain/constants"
)

type (
	MfaGenerateChallengeRequest struct {
		Type           constants.ChallengeType     `json:"type" binding:"required,mfa_challenge_type"`
		DeliveryMethod constants.MfaDeliveryMethod `json:"deliveryMethod" binding:"omitempty,mfa_delivery_method"`
		IdToken        string                      `json:"idToken"`

		CalimacoSession string `json:"-"` // this should not comes from request
		AccessToken     string `json:"-"` // this should not comes from request
		DeviceId        string `json:"-"` // this should not comes from request
	}

	MfaVerifyChallengeRequest struct {
		ChallengeId string `json:"challengeId" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`
	}

	MfaConfigurationRequest struct {
		Activate          bool                         `json:"activate" binding:"required"`                            // requerido
		SuggestActivation *bool                        `json:"suggestActivation"`                                      // opcional
		DeliveryMethod    *constants.MfaDeliveryMethod `json:"deliveryMethod" binding:"omitempty,mfa_delivery_method"` // opcional

	}
)
