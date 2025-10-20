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

		MfaSession string `json:"mfaSession,omitempty"`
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

	MfaVerifyResponseDto struct {
		MfaToken string `json:"mfaToken"`
	}

	MfaGenerateDeviceDto struct {
		IP             string
		UserAgent      string
		AcceptLanguage string
		RulesetVersion string
	}

	MfaSessionPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}
)
