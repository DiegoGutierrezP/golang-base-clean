package requests

import (
	"msa-auth-mfa/internal/domain/constants/challengetype"
	"msa-auth-mfa/internal/domain/constants/twofamethod"
)

type (
	MfaGenerateChallengeRequest struct {
		Type           challengetype.ChallengeType `json:"type" binding:"required"`
		DeliveryMethod twofamethod.TwofaMethod     `json:"deliveryMethod"`
		MfaSession     string                      `json:"session"`

		CalimacoSession string `json:"-"` // this should not comes from request
		AccessToken     string `json:"-"` // this should not comes from request
		DeviceId        string `json:"-"` // this should not comes from request
	}

	MfaVerifyChallengeRequest struct {
		ChallengeId string `json:"challengeId" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`
	}

	MfaActivatedRequest struct {
		TwofaMethod   twofamethod.TwofaMethod `json:"twofaMethod" binding:"omitempty,oneof=email sms"`
		TwofaActivate bool                    `json:"twofaActivate"`
	}
)
