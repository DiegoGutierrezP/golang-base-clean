package responses

import (
	"msa-auth-mfa/internal/domain/constants"
)

type (
	MfaChallengeResponse struct {
		ChallengeId    string                      `json:"challengeId"`
		DeliveryMethod constants.MfaDeliveryMethod `json:"deliveryMethod,omitempty"`
		Destination    string                      `json:"destination,omitempty"`
		Ttl            int                         `json:"ttl,omitempty"`
	}

	MfaVerifyResponse struct {
		MfaToken string `json:"mfaToken"`
	}
)
