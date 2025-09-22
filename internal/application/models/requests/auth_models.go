package requests

type (
	AuthLoginRequest struct {
		Alias    string `json:"alias" binding:"required"`
		Password string `json:"password" binding:"required"`
		Captcha  string `json:"captcha" binding:"required"`
	}
)
