package requests

type (
	MfaChallengeRequest struct {
		ChallengeId string `json:"challengeId"`
	}

	MfaChallengeSessionRequest struct {
		CalimacoSession string `json:"calimacoSession"`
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
