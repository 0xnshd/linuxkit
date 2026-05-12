package internal

import (
	"crypto/rand"
	"encoding/base64"
)

func ShortID(n int) string {
	// Need ceil(n*6/8) = ceil(n*3/4) random bytes to get n base64 chars
	b := make([]byte, (n*3+3)/4)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:n]
}
