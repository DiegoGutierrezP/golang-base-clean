package requests

type (
	AuthLoginRequest struct {
		Alias    string `json:"alias" binding:"required"`
		Password string `json:"password" binding:"required"`
		Captcha  string `json:"captcha" binding:"required"`
	}
	AuthVerifyLoginRequest struct {
		Token  string `json:"token" binding:"required"`
		UserId int    `json:"user_id" binding:"required"`
	}
)
