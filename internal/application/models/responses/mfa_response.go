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
		AccessToken     string `json:"accessToken,omitempty"`
		CalimacoSession string `json:"calimacoSession,omitempty"`
		IdToken         string `json:"idToken,omitempty"`

		DeviceId        string `json:"deviceId,omitempty"`
		IsTrustedDevice *bool  `json:"isTrustedDevice,omitempty"`

		MfaToken string `json:"mfaToken,omitempty"`
	}
)
