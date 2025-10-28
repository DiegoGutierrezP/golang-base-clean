package constants

type ChallengeType string

const (
	ChallengeTypeLogin         ChallengeType = "LOGIN"
	ChallengeTypeAuthorization ChallengeType = "AUTHORIZATION"
	ChallengeTypeActivateMFA   ChallengeType = "ACTIVATE_MFA"
)

func IsValidChallengeType(method ChallengeType) bool {
	switch method {
	case ChallengeTypeLogin, ChallengeTypeAuthorization, ChallengeTypeActivateMFA:
		return true
	default:
		return false
	}
}
