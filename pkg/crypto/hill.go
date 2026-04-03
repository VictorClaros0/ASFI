package crypto

import (
	"encoding/base64"
	"errors"
)

// HillCipher implements a 2x2 Hill cipher modulo 256
type HillCipher struct {
	Matrix    [2][2]int
	InvMatrix [2][2]int
}

func NewHill(k11, k12, k21, k22 int) (*HillCipher, error) {
	// Calculate determinant
	det := (k11*k22 - k12*k21) % 256
	if det < 0 {
		det += 256
	}

	// Find modular multiplicative inverse of det mod 256
	invDet := -1
	for i := 1; i < 256; i++ {
		if (det*i)%256 == 1 {
			invDet = i
			break
		}
	}
	if invDet == -1 {
		return nil, errors.New("invalid hill cipher key: determinant has no inverse modulo 256")
	}

	invMatrix := [2][2]int{
		{(k22 * invDet) % 256, (-k12 * invDet) % 256},
		{(-k21 * invDet) % 256, (k11 * invDet) % 256},
	}
	// normalize negatives
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if invMatrix[i][j] < 0 {
				invMatrix[i][j] += 256
			}
		}
	}

	return &HillCipher{
		Matrix:    [2][2]int{{k11, k12}, {k21, k22}},
		InvMatrix: invMatrix,
	}, nil
}

func (h *HillCipher) process(input []byte, matrix [2][2]int) []byte {
	out := make([]byte, len(input))
	for i := 0; i < len(input); i += 2 {
		b1 := int(input[i])
		b2 := 0
		if i+1 < len(input) {
			b2 = int(input[i+1])
		}

		c1 := (b1*matrix[0][0] + b2*matrix[0][1]) % 256
		c2 := (b1*matrix[1][0] + b2*matrix[1][1]) % 256

		out[i] = byte(c1)
		if i+1 < len(input) {
			out[i+1] = byte(c2)
		}
	}
	return out
}

func (h *HillCipher) Encrypt(plaintext string) (string, error) {
	bytes := []byte(plaintext)
	if len(bytes)%2 != 0 {
		bytes = append(bytes, 0) // Padding
	}
	out := h.process(bytes, h.Matrix)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (h *HillCipher) Decrypt(ciphertext string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	out := h.process(bytes, h.InvMatrix)
	// Remove padding if necessary
	if len(out) > 0 && out[len(out)-1] == 0 {
		out = out[:len(out)-1]
	}
	return string(out), nil
}
