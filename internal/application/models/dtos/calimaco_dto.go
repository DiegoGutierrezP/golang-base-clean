package dtos

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/pkg/utils"
)

type CalimacoUser struct {
	Alias           string  `json:"alias"`
	Affiliate       any     `json:"affiliate"`
	UserID          int64   `json:"user"`
	Email           string  `json:"email"`
	Mobile          string  `json:"mobile"`
	FirstName       string  `json:"firstName"`
	LastName        string  `json:"lastName"`
	Gender          string  `json:"gender"`
	Status          string  `json:"status"`
	Db              int     `json:"db"`
	Country         string  `json:"country"`
	Address         string  `json:"address"`
	State           string  `json:"state"`
	StateName       string  `json:"stateName"`
	Province        string  `json:"province"`
	ProvinceName    string  `json:"provinceName"`
	City            string  `json:"city"`
	CityName        string  `json:"cityName"`
	Currency        string  `json:"currency"`
	LastLogin       string  `json:"lastLogin"`
	Company         string  `json:"company"`
	PromotionChoice string  `json:"promotion_choice"`
	NationalID      string  `json:"national_id"`
	NationalType    string  `json:"national_id_type"`
	Nationality     string  `json:"nationality"`
	CountryName     string  `json:"countryName"`
	IpLoginErrors   int     `json:"ip_login_errors"`
	Otp             *string `json:"otp"`         // null → puntero
	FacebookID      *string `json:"facebook_id"` // null → puntero
	GoogleID        *string `json:"google_id"`   // null → puntero
	ClientDevice    string  `json:"client_device"`
	Session         string  `json:"session"`
}
type CalimacoResponse struct {
	Type        string       `json:"type"`
	Company     string       `json:"company"`
	Event       string       `json:"event"`
	Result      string       `json:"result"`
	Ip          string       `json:"ip"`
	Code        int          `json:"code"`
	Description string       `json:"description"`
	User        CalimacoUser `json:"user"`
}

func (cr *CalimacoResponse) IsSuccess() bool {
	return cr.Result == "OK"
}

func (cr *CalimacoResponse) Error() error {
	if !cr.IsSuccess() {
		switch cr.Code {
		case 1:
			return appErrors.NewBadRequestException("hubo un error en el login", appcode.CalimacoLoginGenericError, nil)
		case 2:
			return appErrors.NewUnauthorizedException("credenciales inválidas. Por favor revisa tu usuario y contraseña e inténtalo de nuevo", appcode.CalimacoInvalidCredentials, nil)
		case 3:
			return appErrors.NewBadRequestException("hubo un error. Por favor inténtalo nuevamente", appcode.CalimacoGenericRetryError, nil)
		case 4:
			return appErrors.NewBadRequestException("parece que estás fuera de Perú, por favor", appcode.CalimacoGenericRetryError, nil)
		case 5:
			return appErrors.NewBadRequestException("por tu seguridad, cambia tu contraseña", appcode.CalimacoForcePasswordChange, nil)
		case -1:
			return appErrors.NewBadRequestException("hubo un error. Por favor inténtalo nuevamente", appcode.CalimacoGenericRetryError, nil)
		case -2:
			return appErrors.NewBadRequestException("session inválida", appcode.CalimacoInvalidSession, nil)
		case -26:
			return appErrors.NewBadRequestException("tu cuenta ha sido suspendida", appcode.CalimacoAccountSuspended, nil)
		default:
			return appErrors.NewBadRequestException("Ocurrio un error desconocido", appcode.CalimacoUnknownError, nil)
		}
	}
	return nil
}

func (cu *CalimacoUser) GetMfaDeliveryOptions() *[]MfaDeliveryOptions {
	var options []MfaDeliveryOptions

	if cu.Mobile != "" {
		options = append(options, MfaDeliveryOptions{
			Method:      constants.MfaDeliveryMethodSMS,
			Destination: utils.MaskPhone(cu.Mobile),
		})
	}

	if cu.Email != "" {
		options = append(options, MfaDeliveryOptions{
			Method:      constants.MfaDeliveryMethodEmail,
			Destination: utils.MaskEmail(cu.Email),
		})
	}

	return &options
}
