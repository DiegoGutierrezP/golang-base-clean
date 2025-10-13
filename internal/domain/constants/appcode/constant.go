package appcode

type AppCode string

const (
	// ===== AUTH =====
	SuccessLogin           AppCode = "AUTH_2000" // Login completo (2FA no requerido)
	AuthPendingTwoFA       AppCode = "AUTH_2001" // Login correcto, requiere verificación MFA
	AuthOtpValid           AppCode = "AUTH_2002" // Verificación MFA exitosa (retorna sesión)
	SuggestEnableTwoFA     AppCode = "AUTH_2003" // Login exitoso sin MFA habilitado
	AuthInvalidCredentials AppCode = "AUTH_4001" // Credenciales inválidas
	AuthUserBlocked        AppCode = "AUTH_4002" // Usuario bloqueado
	AuthUserNotFound       AppCode = "AUTH_4004" // Usuario no encontrado

	// ===== MFA / OTP =====
	MfaChallengeCreated AppCode = "MFA_2000" // Challenge generado correctamente
	MfaVerified         AppCode = "MFA_2001" // MFA verificado correctamente
	MfaVerificationFail AppCode = "MFA_4001" // Falló la verificación MFA
	MfaTokenExpired     AppCode = "MFA_4002" // Token MFA expirado
	ErrOtpInvalid       AppCode = "OTP_4003" // OTP inválido
	ErrOtpExpired       AppCode = "OTP_4004" // OTP expirado
)

var Messages = map[AppCode]string{
	// ===== AUTH =====
	SuccessLogin:           "Inicio de sesión exitoso",
	AuthPendingTwoFA:       "Inicio de sesión correcto, requiere verificación MFA",
	AuthOtpValid:           "Verificación MFA exitosa",
	SuggestEnableTwoFA:     "Inicio de sesión exitoso. Se recomienda activar MFA",
	AuthInvalidCredentials: "Credenciales inválidas",
	AuthUserBlocked:        "Usuario bloqueado",
	AuthUserNotFound:       "Usuario no encontrado",

	// ===== MFA / OTP =====
	MfaChallengeCreated: "Challenge MFA generado correctamente",
	MfaVerified:         "MFA verificado correctamente",
	MfaVerificationFail: "Falló la verificación MFA",
	MfaTokenExpired:     "El token MFA ha expirado",
	ErrOtpInvalid:       "El código OTP ingresado no es válido",
	ErrOtpExpired:       "El código OTP ha expirado",
}
