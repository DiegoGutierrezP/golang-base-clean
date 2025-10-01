package utils

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func GenerateChallengeId(userId int64) string {
	challengeId := uuid.New().String()
	challengeId = fmt.Sprintf("%v:%v", userId, challengeId)
	return challengeId
}

func ChallengeRedisKey(challengeId string) string {
	redisKey := fmt.Sprintf("mfa:%v", challengeId)
	return redisKey
}

func GenerateOtpCode(customSecret string) (string, string, error) {
	otpCode, err := GenerateOTP(6)

	if err != nil {
		return "", "", errors.New("error al generar el código otp")
	}

	otpHash := HashOTP(otpCode, []byte(customSecret))

	return otpCode, otpHash, nil
}
