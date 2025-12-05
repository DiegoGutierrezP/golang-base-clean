package appcode

type AppCode string

const (
	InvalidRequestFormat      AppCode = "GEN_4022"
	NotAuthorized             AppCode = "GEN_4001"
	NotAuthorizedInvalidToken AppCode = "GEN_4002"

	// ===== AUTHENTICATION =====
	AuthLoginNotAllowed      AppCode = "AUTH_4010"
	AuthSuccessLogin         AppCode = "AUTH_2000" // Login exitoso, no requiere MFA
	AuthPendingMfa           AppCode = "AUTH_3001" // Login exitoso, requiere verificación MFA
	AuthSuggestMfa           AppCode = "AUTH_3002" // Login exitoso, sugiere activar MFA
	AuthRequireMfa           AppCode = "AUTH_3003" // Login exitoso, requiere activar MFA
	AuthInvalidCredentials   AppCode = "AUTH_4001" // Credenciales inválidas
	AuthRuleRejectedUnknown  AppCode = "AUTH_4019"
	AuthUserNotAuthenticated AppCode = "AUTH_4011" // Usuario no autenticado

	AuthUserQueryFailed             AppCode = "AUTH_5001"
	AuthUserRegistrationFailed      AppCode = "AUTH_5002"
	AuthAccessTokenGenerationFailed AppCode = "AUTH_5003"
	AuthIdTokenGenerationFailed     AppCode = "AUTH_5004"
	AuthRuleEngineFailed            AppCode = "AUTH_5005"

	// ===== MULTI-FACTOR AUTHENTICATION (MFA) / OTP =====
	MfaChallengeCreated AppCode = "MFA_2001" // Challenge MFA generado correctamente
	MfaSuggestActivate  AppCode = "MFA_2006" // Se sugiere activar MFA
	MfaRequireActivate  AppCode = "MFA_2009" // Se requiere activar MFA
	MfaConfigSucess     AppCode = "MFA_2015"

	MfaLoginChallengeVerified         AppCode = "MFA_2010" // Challenge de login verificado
	MfaActivateChallengeVerified      AppCode = "MFA_2011" // Challenge de activación verificado
	MfaAuthorizationChallengeVerified AppCode = "MFA_2012" // Challenge de autorización verificado

	MfaDeviceIdRequired         AppCode = "MFA_DEVICE_4000"
	MfaDeviceNotFound           AppCode = "MFA_DEVICE_4001"
	MfaDeviceInvalidStatus      AppCode = "MFA_DEVICE_4002"
	MfaDeviceExpired            AppCode = "MFA_DEVICE_4003"
	MfaDeviceQueryFailed        AppCode = "MFA_DEVICE_5001"
	MfaDeviceRegistrationFailed AppCode = "MFA_DEVICE_5001"
	MfaDeviceUpdateFailed       AppCode = "MFA_DEVICE_5002"

	MfaChallengeNotFound     AppCode = "MFA_VERIFY_4001"
	MfaUserQueryFailed       AppCode = "MFA_VERIFY_5001"
	MfaOtpInvalid            AppCode = "MFA_VERIFY_4010"
	MfaDeviceMismatch        AppCode = "MFA_VERIFY_4011"
	MfaChallengeDeleteFailed AppCode = "MFA_VERIFY_5002"

	MfaChallengeSourceValidationFailed AppCode = "MFA_CHALLENGE_5005"
	MfaChallengeMissingMethod          AppCode = "MFA_CHALLENGE_4005"
	MfaChallengeInvalidDestination     AppCode = "MFA_CHALLENGE_4006"
	MfaChallengeOtpGenerationFailed    AppCode = "MFA_CHALLENGE_5006"
	MfaChallengeRedisSetFailed         AppCode = "MFA_CHALLENGE_5002"
	MfaChallengeSendFailed             AppCode = "MFA_CHALLENGE_5003"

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

// }
