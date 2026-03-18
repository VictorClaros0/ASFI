package crypto

import (
	"math/rand"
)

type detReader struct {
	r *rand.Rand
}
func (d *detReader) Read(p []byte) (n int, err error) {
	for i := range p {
		p[i] = byte(d.r.Intn(256))
	}
	return len(p), nil
}

// DetReader simulates shared deterministic keys across processes
var DetReader = &detReader{r: rand.New(rand.NewSource(99999))}

// Encryptor defines the standard interface for all 14 algorithms
type Encryptor interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}
