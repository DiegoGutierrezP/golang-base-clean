package constants

type LoginRestrictionType string

const (
	LoginRestrictionTypeLoginNotAllowed LoginRestrictionType = "LOGIN_NOT_ALLOWED"
	LoginRestrictionTypeMfaRequired     LoginRestrictionType = "MFA_FLOW_REQUIRED"
)
