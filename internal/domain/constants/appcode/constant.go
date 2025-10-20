package appcode

type AppCode string

const (
	// ===== AUTHENTICATION =====
	AuthSuccessLogin       AppCode = "AUTH_2000" // Login exitoso, no requiere MFA
	AuthPendingTwoFA       AppCode = "AUTH_2001" // Login exitoso, requiere verificación MFA
	AuthInvalidCredentials AppCode = "AUTH_4001" // Credenciales inválidas
	AuthUserBlocked        AppCode = "AUTH_4002" // Usuario bloqueado
	AuthUserNotFound       AppCode = "AUTH_4004" // Usuario no encontrado

	// ===== MULTI-FACTOR AUTHENTICATION (MFA) / OTP =====
	MfaChallengeCreated AppCode = "MFA_2001" // Challenge MFA generado correctamente
	MfaSuggestActivate  AppCode = "MFA_2006" // Se sugiere activar MFA
	MfaRequireActivate  AppCode = "MFA_2009" // Se requiere activar MFA

	MfaLoginChallengeVerified         AppCode = "MFA_0210" // Challenge de login verificado
	MfaActivateChallengeVerified      AppCode = "MFA_0211" // Challenge de activación verificado
	MfaAuthorizationChallengeVerified AppCode = "MFA_0212" // Challenge de autorización verificado

	// ===== CALIMACO =====
	// ErrCalimacoLoginFailed AppCode = "AUTH_CAL_5001" // Fallo al llamar a la API de login
	CalimacoApiFailed           AppCode = "CALIMACO_5000"
	CalimacoLoginGenericError   AppCode = "CALIMACO_AUTH_4001"
	CalimacoInvalidCredentials  AppCode = "CALIMACO_AUTH_4002"
	CalimacoGenericRetryError   AppCode = "CALIMACO_AUTH_4003"
	CalimacoGeoRestriction      AppCode = "CALIMACO_AUTH_4004"
	CalimacoForcePasswordChange AppCode = "CALIMACO_AUTH_4005"
	CalimacoInvalidSession      AppCode = "CALIMACO_AUTH_4006"
	CalimacoAccountSuspended    AppCode = "CALIMACO_AUTH_4007"
	CalimacoUnknownError        AppCode = "CALIMACO_4999"
)

// var Messages = map[AppCode]string{
// 	// ===== AUTH =====
// 	AuthSuccessLogin: "Inicio de sesión exitoso",
// 	// AuthPendingTwoFA:       "Inicio de sesión correcto, requiere verificación MFA",
// 	// AuthOtpValid:           "Verificación MFA exitosa",
// 	// SuggestEnableTwoFA:     "Inicio de sesión exitoso. Se recomienda activar MFA",
// 	// AuthInvalidCredentials: "Credenciales inválidas",
// 	// AuthUserBlocked:        "Usuario bloqueado",
// 	// AuthUserNotFound:       "Usuario no encontrado",

// 	// ===== MFA / OTP =====

// }
