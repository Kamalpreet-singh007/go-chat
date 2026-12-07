package auth

import(
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)


func CreateSession()(token string,hash []byte, err error) {
	b:= make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(b)
	token = base64.URLEncoding.EncodeToString(b)
	return token, sum[:], nil
}

