package requests

import "msa-auth-mfa/internal/domain/constants/challengetype"

type (
	MfaChallengeRequest struct {
		ChallengeId     string                      `json:"challengeId"`
		CalimacoSession string                      `json:"calimacoSession"`
		Type            challengetype.ChallengeType `json:"type"`
	}

	MfaVerifyRequest struct {
		ChallengeId string `json:"challengeId" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`
	}

	MfaActivatedRequest struct {
		TwofaMethod   string `json:"twofaMethod" binding:"omitempty,oneof=email sms"`
		TwofaActivate bool   `json:"twofaActivate"`
	}
)
