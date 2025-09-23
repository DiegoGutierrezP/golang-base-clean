package auth

import (
	"encoding/base64"
	"encoding/json"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/pkg/utils"
	"time"
)

type VerifyLoginUseCase struct {
	userRepository *repositories.UserRepository
}

func NewVerifyLoginUseCase(userRepository *repositories.UserRepository) *VerifyLoginUseCase {
	return &VerifyLoginUseCase{
		userRepository: userRepository,
	}
}

func (uc *VerifyLoginUseCase) Execute(rq *requests.AuthVerifyLoginRequest) (any, error) {
	user, err := uc.userRepository.FindById(rq.UserId)

	if err != nil {
		return nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", err.Error())
	}

	if user == nil {
		return nil, appErrors.NewNotFoundException("Usuario no encontrado ", "")
	}

	key, err := base64.StdEncoding.DecodeString(user.TwoFASecret)
	if err != nil {
		return nil, appErrors.NewInternalException("Error al decodificar la clave 2FA", err.Error())
	}

	dataBytes, err := utils.DecryptAESGCM(rq.Token, key)
	if err != nil {
		return nil, appErrors.NewBadRequestException(
			"Error al desencriptar el token",
			err.Error(),
		)
	}

	// Parsear JSON
	var payload dtos.AuthLoginTokenPayload
	if err := json.Unmarshal(dataBytes, &payload); err != nil {
		return nil, appErrors.NewBadRequestException(
			"El token no tiene un formato válido",
			err.Error(),
		)
	}

	isExpired := time.Now().UTC().After(payload.Exp)

	result := map[string]any{
		"is_expired": isExpired,
		"payload":    payload,
	}

	return &result, nil

}
