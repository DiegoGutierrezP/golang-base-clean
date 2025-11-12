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

func MfaChallengeTypeValidator(fl validator.FieldLevel) bool {
	chaType, ok := fl.Field().Interface().(constants.ChallengeType)
	if !ok {
		return false
	}
	return constants.IsValidChallengeType(chaType)
}

func MfaConfigurationRequestValidator(sl validator.StructLevel) {
	req := sl.Current().Interface().(requests.MfaConfigurationRequest)

	if req.Activate != nil && *req.Activate && req.DeliveryMethod == nil {
		sl.ReportError(
			req.DeliveryMethod,
			"DeliveryMethod",
			"deliveryMethod",
			"required_if_mfa_active",
			"El campo 'deliveryMethod' es obligatorio cuando MFA está activado.",
		)
	}
}

func MfaGenerateChallengeRequestValidator(sl validator.StructLevel) {
	req := sl.Current().Interface().(requests.MfaGenerateChallengeRequest)

	if req.Type == constants.ChallengeTypeLogin && req.ChallengeId == "" {
		sl.ReportError(
			req.ChallengeId,
			"ChallengeId",
			"challengeId",
			"required_if_type_login",
			"El campo 'challengeId' es obligatorio cuando el tipo de desafio es LOGIN.",
		)
	}
}
