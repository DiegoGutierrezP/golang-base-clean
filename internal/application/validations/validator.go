package validations

import (
	"msa-auth-mfa/internal/application/models/requests"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func Register() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterStructValidation(ValidateMfaActivateConfigRequest, requests.MfaConfigurationRequest{})

		v.RegisterValidation("mfa_delivery_method", MfaDeliveryMethodValidator)
	}
}
