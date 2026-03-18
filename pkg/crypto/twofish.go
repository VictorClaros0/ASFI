package crypto

import (
	"golang.org/x/crypto/twofish"
)

type TwofishCipher struct {
	Key []byte
}

func NewTwofish(key string) *TwofishCipher {
	k := []byte(key)
	// Twofish key must be 16, 24, or 32 bytes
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
	return &TwofishCipher{Key: k}
}

func (t *TwofishCipher) Encrypt(plaintext string) (string, error) {
	block, err := twofish.NewCipher(t.Key)
	if err != nil {
		return "", err
	}
	return EncryptCBC(block, []byte(plaintext))
}

func (t *TwofishCipher) Decrypt(ciphertext string) (string, error) {
	block, err := twofish.NewCipher(t.Key)
	if err != nil {
		return "", err
	}
	return DecryptCBC(block, ciphertext)
}
