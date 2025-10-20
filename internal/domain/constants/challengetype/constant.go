package challengetype

type ChallengeType string

const (
	Login         ChallengeType = "LOGIN"
	Authorization ChallengeType = "AUTHORIZATION"
	ActivateTwoFA ChallengeType = "ACTIVATE_2FA"
)
