package appcode

type AppCode string

const (
	// Auth
	SuccessLogin           AppCode = "AUTH_2000" // Login completo
	AuthPendingTwoFA       AppCode = "AUTH_2001" // Login correcto, pero requiere 2FA
	AuthOtpValid           AppCode = "AUTH_2002" // Login correcto, pero requiere 2FA
	SuggestEnableTwoFA     AppCode = "AUTH_2003" // Login completo
	AuthInvalidCredentials AppCode = "AUTH_4001"
	AuthUserBlocked        AppCode = "AUTH_4002"
	AuthUserNotFound       AppCode = "AUTH_4004"

	// 2FA
	ErrOtpInvalid AppCode = "OTP_4003"
	ErrOtpExpired AppCode = "OTP_4004"
)

var Messages = map[AppCode]string{
	SuccessLogin:           "Inicio de sesión exitoso",
	AuthPendingTwoFA:       "Login correcto, pero requiere 2FA",
	SuggestEnableTwoFA:     "Sugerir habilitar 2FA",
	AuthInvalidCredentials: "Credenciales inválidas",
	AuthUserBlocked:        "Usuario no encontrado",
	ErrOtpInvalid:          "OTP inválido",
}
