package responses

import "msa-auth-mfa/internal/domain/constants/appcode"

type ApiResponse struct {
	Code         appcode.AppCode `json:"code,omitempty"`
	Message      string          `json:"message,omitempty"`
	Data         any             `json:"data,omitempty"`
	ErrorDetails string          `json:"error_details,omitempty"`
}
