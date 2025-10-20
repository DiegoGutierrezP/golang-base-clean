package dtos

import "msa-auth-mfa/internal/domain/constants/twofamethod"

type (
	AuthLoginDto struct {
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

	AuthTokenPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}
)
