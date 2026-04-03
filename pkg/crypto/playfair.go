package crypto

import "encoding/base64"

// Simulating a 256-byte Playfair substitution for simplicity
// A true playfair operates on pairs, this maps pairs over a 16x16 grid
type PlayfairCipher struct {
	Grid    [16][16]byte
	PosMap  map[byte][2]int
}

func NewPlayfair(key []byte) *PlayfairCipher {
	grid := [16][16]byte{}
	posMap := make(map[byte][2]int)
	
	used := make(map[byte]bool)
	idx := 0
	
	// Add key
	for _, b := range key {
		if !used[b] {
			grid[idx/16][idx%16] = b
			posMap[b] = [2]int{idx / 16, idx % 16}
			used[b] = true
			idx++
		}
	}
	
	// Fill rest
	for i := 0; i < 256; i++ {
		b := byte(i)
		if !used[b] {
			grid[idx/16][idx%16] = b
			posMap[b] = [2]int{idx / 16, idx % 16}
			used[b] = true
			idx++
		}
	}
	
	return &PlayfairCipher{Grid: grid, PosMap: posMap}
}

func (p *PlayfairCipher) process(input []byte, encrypt bool) []byte {
	out := make([]byte, len(input))
	
	for i := 0; i < len(input); i += 2 {
		b1 := input[i]
		b2 := byte(0)
		if i+1 < len(input) {
			b2 = input[i+1]
		} else {
			// Ignore odd trailing for strict playfair logic, just copy it
			out[i] = b1
			break
		}
		
		pos1 := p.PosMap[b1]
		pos2 := p.PosMap[b2]
		
		r1, c1 := pos1[0], pos1[1]
		r2, c2 := pos2[0], pos2[1]
		
		shift := 1
		if !encrypt {
			shift = 15 // equivalent to -1 mod 16
		}
		
		if r1 == r2 {
			out[i] = p.Grid[r1][(c1+shift)%16]
			out[i+1] = p.Grid[r2][(c2+shift)%16]
		} else if c1 == c2 {
			out[i] = p.Grid[(r1+shift)%16][c1]
			out[i+1] = p.Grid[(r2+shift)%16][c2]
		} else {
			out[i] = p.Grid[r1][c2]
			out[i+1] = p.Grid[r2][c1]
		}
	}
	return out
}

func (p *PlayfairCipher) Encrypt(plaintext string) (string, error) {
	bytes := []byte(plaintext)
	if len(bytes)%2 != 0 {
		bytes = append(bytes, 0x00) // Padding
	}
	out := p.process(bytes, true)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (p *PlayfairCipher) Decrypt(ciphertext string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	out := p.process(bytes, false)
	// Remove padding if necessary
	if len(out) > 0 && out[len(out)-1] == 0x00 {
		out = out[:len(out)-1]
	}
	return string(out), nil
}
