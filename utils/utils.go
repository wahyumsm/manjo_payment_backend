package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

var SecretKey = "MY_SECRET_KEY"

func GenerateSignature(message string) string {
	h := hmac.New(sha256.New, []byte(SecretKey))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func ValidateSignature(secret, message, signature string) bool {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}
