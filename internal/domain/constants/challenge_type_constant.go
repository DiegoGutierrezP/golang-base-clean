package constants

type ChallengeType string

const (
	ChallengeTypeLogin         ChallengeType = "LOGIN"
	ChallengeTypeAuthorization ChallengeType = "AUTHORIZATION"
	ChallengeTypeActivateMFA   ChallengeType = "ACTIVATE_MFA"
)
