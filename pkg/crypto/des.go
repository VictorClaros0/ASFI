package crypto

import (
	"crypto/des"
)

type DESCipher struct {
	Key []byte
}

func NewDES(key string) *DESCipher {
	k := []byte(key)
	// DES key must be exactly 8 bytes
	if len(k) > 8 {
		k = k[:8]
	} else {
		for len(k) < 8 {
			k = append(k, '0')
		}
	}
	return &DESCipher{Key: k}
}

func (d *DESCipher) Encrypt(plaintext string) (string, error) {
	block, err := des.NewCipher(d.Key)
	if err != nil {
		return "", err
	}
	return EncryptCBC(block, []byte(plaintext))
}

func (d *DESCipher) Decrypt(ciphertext string) (string, error) {
	block, err := des.NewCipher(d.Key)
	if err != nil {
		return "", err
	}
	return DecryptCBC(block, ciphertext)
}
