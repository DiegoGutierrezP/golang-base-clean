package constants

type MfaDeliveryMethod string

const (
	MfaDeliveryMethodSMS   MfaDeliveryMethod = "sms"
	MfaDeliveryMethodEmail MfaDeliveryMethod = "email"
	MfaDeliveryMethodTOTP  MfaDeliveryMethod = "TOTP"
)

func IsValidMfaDeliveryMethod(method MfaDeliveryMethod) bool {
	switch method {
	case MfaDeliveryMethodSMS, MfaDeliveryMethodEmail, MfaDeliveryMethodTOTP:
		return true
	default:
		return false
	}
}
