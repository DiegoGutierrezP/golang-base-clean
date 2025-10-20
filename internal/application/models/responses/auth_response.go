package responses

import "msa-auth-mfa/internal/domain/constants/twofamethod"

type (
	AuthLoginResponse struct {
		AccessToken     string `json:"accessToken,omitempty"`
		CalimacoSession string `json:"calimacoSession,omitempty"`
		DeviceId        string `json:"deviceId,omitempty"`
		CalimacoUser    any    `json:"calimacoResponse,omitempty"`

		MfaSession string `json:"mfaSession,omitempty"`

		ChallengeId    string                  `json:"challengeId,omitempty"`
		DeliveryMethod twofamethod.TwofaMethod `json:"deliveryMethod,omitempty"`
		Destination    string                  `json:"destination,omitempty"`
		Ttl            int                     `json:"ttl,omitempty"`
	}
)
