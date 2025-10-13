package dtos

import (
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"time"
)

type (
	MfaChallengeDto struct {
		ChallengeId    string                  `json:"challengeId"`
		DeliveryMethod twofamethod.TwofaMethod `json:"deliveryMethod,omitempty"`
		Destination    string                  `json:"destination,omitempty"`
		Ttl            int                     `json:"ttl,omitempty"`
	}

	MfaChallengePayload struct {
		ChallengeId         string                      `json:"challengeId"`
		UserId              int64                       `json:"userId"`
		CalimacoId          int64                       `json:"calimacoId"`
		CalimacoSession     string                      `json:"calimacoSession"`
		OtpHash             *string                     `json:"otpHash"`
		DeliveryMethod      *twofamethod.TwofaMethod    `json:"deliveryMethod"`
		DeliveryDestination *string                     `json:"deliveryDestination"`
		Type                challengetype.ChallengeType `json:"type"`
		CreatedAt           time.Time                   `json:"createdAt"`
		UpdatedAt           time.Time                   `json:"updatedAt"`
	}

	MfaTokenPayload struct {
		UserId      int64  `json:"userId"`
		CalimacoId  int64  `json:"calimacoId"`
		ChallengeId string `json:"challengeId"`
	}
)
