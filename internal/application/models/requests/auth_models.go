package requests

type (
	AuthLoginRequest struct {
		Alias    string `json:"alias" binding:"required,email"`
		Password string `json:"password" binding:"required"`
		Captcha  string `json:"captcha" binding:"required"`

		DeviceId  string `json:"-"`
		IP        string `json:"-"`
		UserAgent string `json:"-"`
	}
)
