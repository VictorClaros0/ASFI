package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
)

type RSACipher struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
}

func NewRSA() (*RSACipher, error) {
	// Generate a 2048-bit RSA key pair
	privateKey, err := rsa.GenerateKey(DetReader, 2048)
	if err != nil {
		return nil, err
	}
	return &RSACipher{
		PrivateKey: privateKey,
		PublicKey:  &privateKey.PublicKey,
	}, nil
}

func (r *RSACipher) Encrypt(plaintext string) (string, error) {
	hash := sha256.New()
	ciphertext, err := rsa.EncryptOAEP(hash, rand.Reader, r.PublicKey, []byte(plaintext), nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (r *RSACipher) Decrypt(cryptoText string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	plaintext, err := rsa.DecryptOAEP(hash, rand.Reader, r.PrivateKey, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}
