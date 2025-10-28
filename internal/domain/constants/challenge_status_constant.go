package constants

type ChallengeStatus int

const (
	ChallengeStatusPending  ChallengeStatus = 0
	ChallengeStatusVerified ChallengeStatus = 1
	ChallengeStatusExpired  ChallengeStatus = 2
)
