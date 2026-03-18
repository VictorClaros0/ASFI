package crypto

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// PKCS7Padding pads the plaintext
func PKCS7Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// PKCS7UnPadding unpads the plaintext
func PKCS7UnPadding(origData []byte) ([]byte, error) {
	length := len(origData)
	if length == 0 {
		return nil, errors.New("cannot unpad empty data")
	}
	unpadding := int(origData[length-1])
	if unpadding > length {
		return nil, errors.New("invalid padding duration")
	}
	return origData[:(length - unpadding)], nil
}

// EncryptCBC generic CBC encryptor
func EncryptCBC(block cipher.Block, plaintext []byte) (string, error) {
	blockSize := block.BlockSize()
	plaintext = PKCS7Padding(plaintext, blockSize)
	
	ciphertext := make([]byte, blockSize+len(plaintext))
	iv := ciphertext[:blockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[blockSize:], plaintext)
	
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptCBC generic CBC decryptor
func DecryptCBC(block cipher.Block, cryptoText string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	
	blockSize := block.BlockSize()
	if len(ciphertext) < blockSize {
		return "", errors.New("ciphertext too short")
	}
	
	iv := ciphertext[:blockSize]
	ciphertext = ciphertext[blockSize:]
	
	if len(ciphertext)%blockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}
	
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)
	
	plaintext, err := PKCS7UnPadding(ciphertext)
	if err != nil {
		return "", err
	}
	
	return string(plaintext), nil
}
