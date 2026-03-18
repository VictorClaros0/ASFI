package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
)

// ECCCipher implements a basic ECIES (Elliptic Curve Integrated Encryption Scheme)
// using ECDH over P-256 + AES-GCM
type ECCCipher struct {
	PrivateKey *ecdh.PrivateKey
	PublicKey  *ecdh.PublicKey
}

func NewECC() (*ECCCipher, error) {
	privateKey, err := ecdh.P256().GenerateKey(DetReader)
	if err != nil {
		return nil, err
	}
	return &ECCCipher{
		PrivateKey: privateKey,
		PublicKey:  privateKey.PublicKey(),
	}, nil
}

func (e *ECCCipher) Encrypt(plaintext string) (string, error) {
	// 1. Generate an ephemeral key pair
	ephemeralPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	
	// 2. ECDH to get shared secret
	sharedSecret, err := ephemeralPriv.ECDH(e.PublicKey)
	if err != nil {
		return "", err
	}
	
	// 3. Derive AES key using SHA256 of the shared secret
	hash := sha256.Sum256(sharedSecret)
	
	// 4. Encrypt with AES-GCM
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", err
	}
	
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	
	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	
	ciphertext := aesgcm.Seal(nonce, nonce, []byte(plaintext), nil)
	
	// Concat the ephemeral public key bytes and the ciphertext
	// Size of P-256 public key uncompressed is 65 bytes
	ephemeralPubBytes := ephemeralPriv.PublicKey().Bytes()
	finalCiphertext := append(ephemeralPubBytes, ciphertext...)
	
	return base64.StdEncoding.EncodeToString(finalCiphertext), nil
}

func (e *ECCCipher) Decrypt(cryptoText string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	
	// P-256 uncompressed public key length is 65 bytes
	if len(data) < 65 {
		return "", errors.New("invalid ecc ciphertext")
	}
	
	ephemeralPubBytes := data[:65]
	ciphertext := data[65:]
	
	ephemeralPub, err := ecdh.P256().NewPublicKey(ephemeralPubBytes)
	if err != nil {
		return "", err
	}
	
	// ECDH to get shared secret
	sharedSecret, err := e.PrivateKey.ECDH(ephemeralPub)
	if err != nil {
		return "", err
	}
	
	// Derive AES key
	hash := sha256.Sum256(sharedSecret)
	
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", err
	}
	
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	
	nonceSize := aesgcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	
	nonce, ciphertextData := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesgcm.Open(nil, nonce, ciphertextData, nil)
	if err != nil {
		return "", err
	}
	
	return string(plaintext), nil
}
