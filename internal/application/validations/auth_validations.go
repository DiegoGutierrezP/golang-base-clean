package validations

import (
	dto "msa-auth-mfa/internal/application/models/requests"

	"github.com/go-playground/validator/v10"
)

func ValidateActivatedConfigRequest(sl validator.StructLevel) {
	req := sl.Current().Interface().(dto.MfaActivatedRequest)

	if req.TwofaActivate && req.TwofaMethod == "" {
		sl.ReportError(req.TwofaMethod, "TwofaMethod", "twofaMethod", "required_if_activate", "")
	}
}
