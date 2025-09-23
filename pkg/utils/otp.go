package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"math/big"
)

func GenerateOTP(length int) (string, error) {
	if length <= 0 || length > 9 {
		return "", fmt.Errorf("la longitud debe ser mayor a 0 y menor a 10")
	}

	// límite = 10^length
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil)

	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	// Formatear con ceros a la izquierda
	format := fmt.Sprintf("%%0%dd", length)
	return fmt.Sprintf(format, n.Int64()), nil
}

func HashOTP(otp string, secretKey []byte) string {
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(otp))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyOTP(otp string, storedHash string, secretKey []byte) bool {
	expected := HashOTP(otp, secretKey)
	// Comparación en tiempo constante
	if subtle.ConstantTimeCompare([]byte(expected), []byte(storedHash)) == 1 {
		return true
	}
	return false
}
