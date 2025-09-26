package dtos

import "time"

type (
	AuthLoginPayload struct {
		UserId          int       `json:"user_id"`
		CalimacoId      int       `json:"calimaco_id"`
		CalimacoSession string    `json:"calimaco_session"`
		OtpHash         *string   `json:"otp_hash"`
		CreatedAt       time.Time `json:"created_at"`
		UpdatedAt       time.Time `json:"updated_at"`
	}

	AuthChallengeDto struct {
		ChallengeId string `json:"challenge_id"`
		TwofaMethod string `json:"twofa_method,omitempty"`
		Destination string `json:"destination,omitempty"`
		Ttl         int    `json:"ttl,omitempty"`
	}
)
