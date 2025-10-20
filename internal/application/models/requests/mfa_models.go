package requests

import (
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
)

type (
	MfaChallengeRequest struct {
		Type           challengetype.ChallengeType `json:"type" binding:"required"`
		DeliveryMethod twofamethod.TwofaMethod     `json:"deliveryMethod"`

		MfaSession string `json:"session"`
	}

	MfaVerifyRequest struct {
		ChallengeId string `json:"challengeId" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`
	}

	MfaActivatedRequest struct {
		TwofaMethod   twofamethod.TwofaMethod `json:"twofaMethod" binding:"omitempty,oneof=email sms"`
		TwofaActivate bool                    `json:"twofaActivate"`
	}
)
