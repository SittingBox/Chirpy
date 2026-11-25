package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func MakeRefreshToken() string {

	randBytes := make([]byte, 32)

	_, err := rand.Read(randBytes)
	if err != nil {
		return ""
	}

	randHexString := hex.EncodeToString(randBytes)

	return randHexString
}
