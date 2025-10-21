package responses

import (
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/domain/constants"
)

type (
	AuthLoginResponse struct {
		AccessToken     string `json:"accessToken,omitempty"`
		CalimacoSession string `json:"calimacoSession,omitempty"`
		DeviceId        string `json:"deviceId,omitempty"`
		IdToken         string `json:"idToken,omitempty"`
		// CalimacoUser    any    `json:"calimacoResponse,omitempty"`

		ChallengeId    string                      `json:"challengeId,omitempty"`
		DeliveryMethod constants.MfaDeliveryMethod `json:"deliveryMethod,omitempty"`
		Destination    string                      `json:"destination,omitempty"`
		Ttl            int                         `json:"ttl,omitempty"`

		MfaDeliveryOptions *[]dtos.MfaDeliveryOptions `json:"mfaDeliveryOptions,omitempty"`
	}
)
