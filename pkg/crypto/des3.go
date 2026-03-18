package crypto

import (
	"crypto/des"
)

type TripleDESCipher struct {
	Key []byte
}

func NewTripleDES(key string) *TripleDESCipher {
	k := []byte(key)
	// 3DES key must be exactly 24 bytes
	if len(k) > 24 {
		k = k[:24]
	} else {
		for len(k) < 24 {
			k = append(k, '0')
		}
	}
	return &TripleDESCipher{Key: k}
}

func (t *TripleDESCipher) Encrypt(plaintext string) (string, error) {
	block, err := des.NewTripleDESCipher(t.Key)
	if err != nil {
		return "", err
	}
	return EncryptCBC(block, []byte(plaintext))
}

func (t *TripleDESCipher) Decrypt(ciphertext string) (string, error) {
	block, err := des.NewTripleDESCipher(t.Key)
	if err != nil {
		return "", err
	}
	return DecryptCBC(block, ciphertext)
}
