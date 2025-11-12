package validations

import (
	"fmt"
	"msa-auth-mfa/internal/application/models/requests"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func Register() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// v.RegisterStructValidation(MfaConfigurationRequestValidator, requests.MfaConfigurationRequest{})
		v.RegisterStructValidation(MfaGenerateChallengeRequestValidator, requests.MfaGenerateChallengeRequest{})

		v.RegisterValidation("mfa_delivery_method", MfaDeliveryMethodValidator)
		v.RegisterValidation("mfa_challenge_type", MfaChallengeTypeValidator)
	}
}

func ParseValidationErrors(err error) string {
	var messages []string

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrors {
			field := fieldErr.Field()
			tag := fieldErr.Tag()

			fmt.Println(field)

			var msg string
			switch tag {
			case "required":
				msg = fmt.Sprintf("El campo '%s' es obligatorio.", field)
			case "email":
				msg = fmt.Sprintf("El campo '%s' debe ser un correo electrónico válido.", field)
			case "min":
				msg = fmt.Sprintf("El campo '%s' debe tener al menos %s caracteres.", field, fieldErr.Param())
			case "max":
				msg = fmt.Sprintf("El campo '%s' no debe exceder %s caracteres.", field, fieldErr.Param())
			case "len":
				msg = fmt.Sprintf("El campo '%s' debe tener exactamente %s caracteres.", field, fieldErr.Param())
			case "mfa_delivery_method":
				msg = fmt.Sprintf("El campo '%s' no es un método válido.", field)
			case "mfa_challenge_type":
				msg = fmt.Sprintf("El campo '%s' no es un tipo válido.", field)
			default:
				msg = fmt.Sprintf("El campo '%s' no es válido.", field)
			}

			messages = append(messages, msg)
		}

		return strings.Join(messages, "; ")
	}

	return err.Error()
}
