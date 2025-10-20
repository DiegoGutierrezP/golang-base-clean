package dtos

type (
	AuthTokenPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}
)
