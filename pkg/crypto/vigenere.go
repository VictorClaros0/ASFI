package crypto

import "encoding/base64"

// VigenereCipher implements modulo 256 Vigenere
type VigenereCipher struct {
	Key []byte
}

func NewVigenere(key string) *VigenereCipher {
	k := []byte(key)
	if len(k) == 0 {
		k = []byte("DEFAULTKEY")
	}
	return &VigenereCipher{Key: k}
}

func (v *VigenereCipher) Encrypt(plaintext string) (string, error) {
	bytes := []byte(plaintext)
	for i := range bytes {
		bytes[i] = bytes[i] + v.Key[i%len(v.Key)]
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func (v *VigenereCipher) Decrypt(ciphertext string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	for i := range bytes {
		bytes[i] = bytes[i] - v.Key[i%len(v.Key)]
	}
	return string(bytes), nil
}
