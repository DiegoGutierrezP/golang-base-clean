package dtos

type (
	AuthLoginDto struct {
		AccessToken      string `json:"accessToken"`
		CalimacoSession  string `json:"calimacoSession"`
		Signature        string `json:"signature"`
		CalimacoResponse any    `json:"calimacoResponse"`
	}

	AuthTokenPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}
)
