package requests

type (
	// AuthLoginRequest representa la solicitud para iniciar sesión
	// @Description Contiene las credenciales del usuario y el captcha de validación
	AuthLoginRequest struct {
		// Alias del usuario (email)
		Alias string `json:"alias" binding:"required,email" example:"usuario@dominio.com"`
		// Contraseña del usuario
		Password string `json:"password" binding:"required" example:"MiContraseñaSegura123"`
		// Código captcha para validación
		Captcha string `json:"captcha" binding:"required" example:"XyZ123"`

		DeviceId string `json:"-"`
	}
)
