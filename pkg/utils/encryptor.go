package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"io"
)

// Genera una clave aleatoria de n bytes (ej: 32 bytes para AES-256)
func GenerateKey(n int) ([]byte, error) {
	key := make([]byte, n)
	_, err := io.ReadFull(rand.Reader, key)
	return key, err
}

func GenerateClientSecret() string {
	key := make([]byte, 20) // 160 bits recomendado
	_, _ = rand.Read(key)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)
}

// Encriptar usando AES-GCM, devuelve ciphertext codificado en base64
func EncryptAESGCM(plain []byte, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Nonce de tamaño recomendado para GCM: 12 bytes
	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesgcm.Seal(nonce, nonce, plain, nil) // prefix nonce para facilitar el transporte
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Desencriptar base64 ciphertext que incluye nonce como prefijo
func DecryptAESGCM(encBase64 string, key []byte) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encBase64)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := aesgcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext demasiado corto")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plain, nil
}

func EncryptStringAESGCM(plain string, key []byte) (string, error) {
	return EncryptAESGCM([]byte(plain), key)
}

func DecryptStringAESGCM(encBase64 string, key []byte) (string, error) {
	plain, err := DecryptAESGCM(encBase64, key)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// convertir a base64 (para AES)
func KeyAsBase64(key []byte) string {
	return base64.StdEncoding.EncodeToString(key)
}

// convertir a base32 (para TOTP)
func KeyAsBase32(key []byte) string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)
}
