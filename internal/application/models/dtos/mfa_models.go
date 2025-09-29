package dtos

import (
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"time"
)

type (
	MfaChallengeDto struct {
		ChallengeId    string `json:"challengeId"`
		DeliveryMethod string `json:"deliveryMethod,omitempty"`
		Destination    string `json:"destination,omitempty"`
		Ttl            int    `json:"ttl,omitempty"`
	}

	MfaChallengePayload struct {
		UserId              int                         `json:"userId"`
		CalimacoId          int                         `json:"calimacoId"`
		CalimacoSession     string                      `json:"calimacoSession"`
		OtpHash             *string                     `json:"otpHash"`
		DeliveryMethod      *twofamethod.TwofaMethod    `json:"deliveryMethod"`
		DeliveryDestination *string                     `json:"deliveryDestination"`
		Type                challengetype.ChallengeType `json:"type"`
		CreatedAt           time.Time                   `json:"createdAt"`
		UpdatedAt           time.Time                   `json:"updatedAt"`
	}
)
