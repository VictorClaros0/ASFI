package crypto

import (
	"golang.org/x/crypto/blowfish"
)

type BlowfishCipher struct {
	Key []byte
}

func NewBlowfish(key string) *BlowfishCipher {
	k := []byte(key)
	// Blowfish key can be 1 to 56 bytes
	if len(k) < 1 {
		k = []byte("default")
	}
	if len(k) > 56 {
		k = k[:56]
	}
	return &BlowfishCipher{Key: k}
}

func (b *BlowfishCipher) Encrypt(plaintext string) (string, error) {
	block, err := blowfish.NewCipher(b.Key)
	if err != nil {
		return "", err
	}
	return EncryptCBC(block, []byte(plaintext))
}

func (b *BlowfishCipher) Decrypt(ciphertext string) (string, error) {
	block, err := blowfish.NewCipher(b.Key)
	if err != nil {
		return "", err
	}
	return DecryptCBC(block, ciphertext)
}
