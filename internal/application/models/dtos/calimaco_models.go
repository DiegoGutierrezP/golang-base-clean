package dtos

type CalimacoLoginUser struct {
	Alias           string  `json:"alias"`
	UserID          int     `json:"user"`
	Email           string  `json:"email"`
	Status          string  `json:"status"`
	Db              int     `json:"db"`
	Country         string  `json:"country"`
	LastLogin       string  `json:"lastLogin"`
	Company         string  `json:"company"`
	PromotionChoice string  `json:"promotion_choice"`
	NationalID      string  `json:"national_id"`
	IpLoginErrors   int     `json:"ip_login_errors"`
	Otp             *string `json:"otp"`         // null → puntero
	FacebookID      *string `json:"facebook_id"` // null → puntero
	GoogleID        *string `json:"google_id"`   // null → puntero
	ClientDevice    string  `json:"client_device"`
	Session         string  `json:"session"`
}

type CalimacoLoginResponse struct {
	Type        string            `json:"type"`
	Company     string            `json:"company"`
	Event       string            `json:"event"`
	Result      string            `json:"result"`
	Ip          string            `json:"ip"`
	Code        int               `json:"code"`
	Description string            `json:"description"`
	User        CalimacoLoginUser `json:"user"`
}
