package crypto

import (
	"crypto/aes"
)

type AESCipher struct {
	Key []byte
}

func NewAES(key string) *AESCipher {
	k := []byte(key)
	// AES key must be 16, 24, or 32 bytes
	if len(k) > 32 {
		k = k[:32]
	} else if len(k) > 24 {
		for len(k) < 32 {
			k = append(k, '0')
		}
	} else if len(k) > 16 {
		for len(k) < 24 {
			k = append(k, '0')
		}
	} else {
		for len(k) < 16 {
			k = append(k, '0')
		}
	}
	return &AESCipher{Key: k}
}

func (a *AESCipher) Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(a.Key)
	if err != nil {
		return "", err
	}
	return EncryptCBC(block, []byte(plaintext))
}

func (a *AESCipher) Decrypt(ciphertext string) (string, error) {
	block, err := aes.NewCipher(a.Key)
	if err != nil {
		return "", err
	}
	return DecryptCBC(block, ciphertext)
}
