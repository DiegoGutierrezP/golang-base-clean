package twofamethod

type TwofaMethod string

const (
	SMS   TwofaMethod = "sms"
	Email TwofaMethod = "email"
	TOTP  TwofaMethod = "TOTP"
)
