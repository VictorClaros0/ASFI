package crypto

import (
	"crypto/ecdh"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"os"
)

const keystoreFile = "C:/Users/hugho/Desktop/bddsDistri/crypto_keys.json"

type persistedKeys struct {
	RSAPriv  []byte `json:"rsa_priv"`
	ECCPriv  []byte `json:"ecc_priv"`
	ElgP     string `json:"elg_p"`
	ElgG     string `json:"elg_g"`
	ElgY     string `json:"elg_y"`
	ElgX     string `json:"elg_x"`
}

// SaveKeys persists asymmetric keys to disk so all processes share the same keys.
func SaveKeys(rsaC *RSACipher, eccC *ECCCipher, elgC *ElGamalCipher) error {
	rsaBytes := x509.MarshalPKCS1PrivateKey(rsaC.PrivateKey)
	eccBytes := eccC.PrivateKey.Bytes()

	pk := persistedKeys{
		RSAPriv: rsaBytes,
		ECCPriv: eccBytes,
		ElgP:    elgC.P.String(),
		ElgG:    elgC.G.String(),
		ElgY:    elgC.Y.String(),
		ElgX:    elgC.X.String(),
	}
	data, err := json.Marshal(pk)
	if err != nil {
		return err
	}
	return os.WriteFile(keystoreFile, data, 0600)
}

// LoadKeys loads persisted keys from disk. Returns nil if file doesn't exist.
func LoadKeys() (rsaC *RSACipher, eccC *ECCCipher, elgC *ElGamalCipher, err error) {
	data, err := os.ReadFile(keystoreFile)
	if err != nil {
		return nil, nil, nil, err // File doesn't exist yet
	}

	var pk persistedKeys
	if err = json.Unmarshal(data, &pk); err != nil {
		return nil, nil, nil, err
	}

	// RSA
	rsaKey, err := x509.ParsePKCS1PrivateKey(pk.RSAPriv)
	if err != nil {
		return nil, nil, nil, err
	}
	rsaC = &RSACipher{PrivateKey: rsaKey, PublicKey: &rsaKey.PublicKey}

	// ECC
	curve := ecdh.P256()
	eccPriv, err := curve.NewPrivateKey(pk.ECCPriv)
	if err != nil {
		return nil, nil, nil, err
	}
	eccC = &ECCCipher{PrivateKey: eccPriv, PublicKey: eccPriv.PublicKey()}

	// ElGamal
	p := new(big.Int); p.SetString(pk.ElgP, 10)
	g := new(big.Int); g.SetString(pk.ElgG, 10)
	y := new(big.Int); y.SetString(pk.ElgY, 10)
	x := new(big.Int); x.SetString(pk.ElgX, 10)
	elgC = &ElGamalCipher{P: p, G: g, Y: y, X: x}

	return rsaC, eccC, elgC, nil
}
