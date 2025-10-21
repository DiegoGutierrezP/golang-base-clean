package dtos

type (
	AuthAccessTokenPayload struct {
		UserId     int64  `json:"userId"`
		CalimacoId int64  `json:"calimacoId"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
	}

	AuthIdTokenPayload struct {
		UserId       int64        `json:"userId"`
		CalimacoUser CalimacoUser `json:"calimacoUser"`
	}
)
