package mfa

import (
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
)

type MfaActivatedUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
}

func NewMfaActivatedUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	userRepository *repositories.UserRepository) *MfaActivatedUseCase {

	return &MfaActivatedUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
	}
}

func (uc *MfaActivatedUseCase) Execute(payload *requests.MfaActivatedRequest, calimacoSession string) (bool, error) {

	calimacoResponse, err := uc.calimacoGateway.GetUserDetails(calimacoSession)

	fmt.Println("calimacoResponse", calimacoResponse)
	if err != nil {
		return false, appErrors.NewInternalException("Ocurrio al obtener la información del usuario desde calimaco", "", err)
	}

	if !calimacoResponse.IsSuccess() {
		return false, calimacoResponse.Error()
	}

	calimacoUser := calimacoResponse.User

	fmt.Println("calimacoUser", calimacoUser)

	user, err := uc.userRepository.FindByCalimacoId(int64(calimacoUser.UserID))

	if err != nil {
		return false, appErrors.NewBadRequestException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return false, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	err = uc.userRepository.UpdateTwoFAMethod(user.CalimacoID, payload)

	if err != nil {
		return false, appErrors.NewInternalException("Ocurrio un error al actualizar al usuario", "", err)
	}

	return true, nil

}
