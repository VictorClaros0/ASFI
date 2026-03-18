package crypto

import "encoding/base64"

// AtbashCipher implements modulo 256 Atbash (255 - byte)
type AtbashCipher struct{}

func NewAtbash() *AtbashCipher {
	return &AtbashCipher{}
}

func (a *AtbashCipher) Encrypt(plaintext string) (string, error) {
	bytes := []byte(plaintext)
	for i := range bytes {
		bytes[i] = 255 - bytes[i]
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func (a *AtbashCipher) Decrypt(ciphertext string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	for i := range bytes {
		bytes[i] = 255 - bytes[i]
	}
	return string(bytes), nil
}
