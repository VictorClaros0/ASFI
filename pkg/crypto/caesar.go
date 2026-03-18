package crypto

import "encoding/base64"

// CaesarCipher implements modulo 256 Caesar
type CaesarCipher struct {
	Shift byte
}

func NewCaesar(shift byte) *CaesarCipher {
	return &CaesarCipher{Shift: shift}
}

func (c *CaesarCipher) Encrypt(plaintext string) (string, error) {
	bytes := []byte(plaintext)
	for i := range bytes {
		bytes[i] = bytes[i] + c.Shift
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func (c *CaesarCipher) Decrypt(ciphertext string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	for i := range bytes {
		bytes[i] = bytes[i] - c.Shift
	}
	return string(bytes), nil
}
