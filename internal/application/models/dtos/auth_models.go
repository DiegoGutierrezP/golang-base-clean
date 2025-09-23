package dtos

import "time"

type (
	AuthLoginTokenPayload struct {
		UserId     int       `json:"user_id"`
		CalimacoId int       `json:"calimaco_id"`
		Alias      string    `json:"alias"`
		Email      string    `json:"email"`
		Password   string    `json:"password"`
		Iat        time.Time `json:"iat"`
		Exp        time.Time `json:"exp"`
	}
)
