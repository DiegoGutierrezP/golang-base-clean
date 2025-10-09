package dtos

type (
	AuthLoginDto struct {
		AccessToken      string `json:"accessToken"`
		CalimacoSession  string `json:"calimacoSession"`
		Signature        string `json:"signature"`
		CalimacoResponse any    `json:"calimacoResponse"`
	}
)
