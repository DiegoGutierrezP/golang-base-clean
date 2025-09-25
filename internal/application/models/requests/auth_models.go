package requests

type (
	AuthLoginRequest struct {
		Alias    string `json:"alias" binding:"required,email"`
		Password string `json:"password" binding:"required"`
		Captcha  string `json:"captcha" binding:"required"`
	}
	AuthVerifyLoginRequest struct {
		Token  string `json:"token" binding:"required"`
		UserId int    `json:"user_id" binding:"required,number"`
	}

	AuthMfaChallengeRequest struct {
		ChallengeId string `json:"challenge_id" binding:"required"`
	}

	AuthMfaVerifyRequest struct {
		ChallengeId string `json:"challenge_id" binding:"required"`
		Otp         string `json:"otp" binding:"required,len=6"`
	}
)
