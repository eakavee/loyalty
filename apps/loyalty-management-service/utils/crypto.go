package utils

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"strings"
)

// Generates a HMAC signature for the given data using the provided key
func GenerateHMACSignature(data, key string) string {
	h := hmac.New(sha1.New, []byte(key))
	h.Write([]byte(data))
	signature := hex.EncodeToString(h.Sum(nil))
	return strings.ToUpper(signature)
}
