package dtos

import (
	"msa-auth-mfa/internal/domain/constants"
	"time"
)

type (
	MfaChallengePayload struct {
		ChallengeId         string                      `json:"challengeId"`
		UserId              int64                       `json:"userId"`
		CalimacoId          int64                       `json:"calimacoId"`
		CalimacoSession     string                      `json:"calimacoSession"`
		OtpHash             string                      `json:"otpHash"`
		DeliveryMethod      constants.MfaDeliveryMethod `json:"deliveryMethod"`
		DeliveryDestination string                      `json:"deliveryDestination"`
		DeviceId            string                      `json:"deviceId,omitempty"`
		DeviceFingerprint   string                      `json:"deviceFingerprint,omitempty"`
		Type                constants.ChallengeType     `json:"type"`
		CreatedAt           time.Time                   `json:"createdAt"`
		UpdatedAt           time.Time                   `json:"updatedAt"`
	}

	MfaTokenPayload struct {
		UserId      int64  `json:"userId"`
		CalimacoId  int64  `json:"calimacoId"`
		ChallengeId string `json:"challengeId"`
	}

	MfaGenerateDeviceDto struct {
		IP             string
		UserAgent      string
		AcceptLanguage string
		RulesetVersion string
	}

	MfaSessionPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}

	MfaDeliveryOptions struct {
		Method      constants.MfaDeliveryMethod `json:"method"`      // Ej: "sms", "email"
		Destination string                      `json:"destination"` // Ej: "+51987654321",
	}
)
