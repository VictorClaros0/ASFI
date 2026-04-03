package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"golang.org/x/crypto/chacha20poly1305"
	"io"
)

type ChaCha20Cipher struct {
	Key []byte
}

func NewChaCha20(key string) *ChaCha20Cipher {
	k := []byte(key)
	// ChaCha20-Poly1305 key MUST be exactly 32 bytes
	if len(k) > 32 {
		k = k[:32]
	} else {
		for len(k) < 32 {
			k = append(k, '0')
		}
	}
	return &ChaCha20Cipher{Key: k}
}

func (c *ChaCha20Cipher) Encrypt(plaintext string) (string, error) {
	aead, err := chacha20poly1305.New(c.Key)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (c *ChaCha20Cipher) Decrypt(cryptoText string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}

	aead, err := chacha20poly1305.New(c.Key)
	if err != nil {
		return "", err
	}

	nonceSize := aead.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertextPart := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aead.Open(nil, nonce, ciphertextPart, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
