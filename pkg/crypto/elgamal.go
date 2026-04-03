package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
)

// ElGamalCipher implements a basic ElGamal over multi-precision integers
type ElGamalCipher struct {
	P, G, Y, X *big.Int // X is private, Y is public
}

type elGamalCiphertext struct {
	C1 []byte
	C2 []byte
}

func NewElGamal() (*ElGamalCipher, error) {
	// Use a small safe prime for demonstration simplicity
	// In production, this must be 2048+ bits
	// We'll generate a 512-bit prime here for speed
	p, err := rand.Prime(DetReader, 512)
	if err != nil {
		return nil, err
	}

	g := big.NewInt(2)
	
	// Private key x (random < p-1)
	x, err := rand.Int(DetReader, new(big.Int).Sub(p, big.NewInt(1)))
	if err != nil {
		return nil, err
	}
	if x.Sign() == 0 {
		x.SetInt64(1)
	}
	
	// Public key y = g^x mod p
	y := new(big.Int).Exp(g, x, p)
	
	return &ElGamalCipher{
		P: p, G: g, Y: y, X: x,
	}, nil
}

func (e *ElGamalCipher) Encrypt(plaintext string) (string, error) {
	mBytes := []byte(plaintext)
	m := new(big.Int).SetBytes(mBytes)
	
	if m.Cmp(e.P) >= 0 {
		return "", errors.New("message too large for ElGamal prime")
	}
	
	// random k
	k, err := rand.Int(rand.Reader, new(big.Int).Sub(e.P, big.NewInt(1)))
	if err != nil {
		return "", err
	}
	if k.Sign() == 0 {
		k.SetInt64(1)
	}
	
	// c1 = g^k mod p
	c1 := new(big.Int).Exp(e.G, k, e.P)
	
	// s = y^k mod p
	s := new(big.Int).Exp(e.Y, k, e.P)
	
	// c2 = m * s mod p
	c2 := new(big.Int).Mul(m, s)
	c2.Mod(c2, e.P)
	
	ct := elGamalCiphertext{
		C1: c1.Bytes(),
		C2: c2.Bytes(),
	}
	
	outBytes, err := json.Marshal(ct)
	if err != nil {
		return "", err
	}
	
	return base64.StdEncoding.EncodeToString(outBytes), nil
}

func (e *ElGamalCipher) Decrypt(cryptoText string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	
	var ct elGamalCiphertext
	if err := json.Unmarshal(data, &ct); err != nil {
		return "", err
	}
	
	c1 := new(big.Int).SetBytes(ct.C1)
	c2 := new(big.Int).SetBytes(ct.C2)
	
	// s = c1^x mod p
	s := new(big.Int).Exp(c1, e.X, e.P)
	
	// s_inv = s^(-1) mod p
	sInv := new(big.Int).ModInverse(s, e.P)
	if sInv == nil {
		return "", errors.New("could not compute modular inverse")
	}
	
	// m = c2 * s_inv mod p
	m := new(big.Int).Mul(c2, sInv)
	m.Mod(m, e.P)
	
	return string(m.Bytes()), nil
}
