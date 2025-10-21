package validations

import (
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/domain/constants"

	"github.com/go-playground/validator/v10"
)

func MfaDeliveryMethodValidator(fl validator.FieldLevel) bool {
	method, ok := fl.Field().Interface().(constants.MfaDeliveryMethod)
	if !ok {
		return false
	}
	return constants.IsValidMfaDeliveryMethod(method)
}

func ValidateMfaActivateConfigRequest(sl validator.StructLevel) {
	req := sl.Current().Interface().(requests.MfaConfigurationRequest)

	if req.Activate && req.DeliveryMethod == nil {
		sl.ReportError(req.DeliveryMethod, "DeliveryMethod", "deliveryMethod", "required_if_active", "")
	}
}
