package constants

type UserDeviceStatus int

const (
	UserDeviceStatusRevoked UserDeviceStatus = 0
	UserDeviceStatusActive  UserDeviceStatus = 1
	UserDeviceStatusExpired UserDeviceStatus = 2
)
