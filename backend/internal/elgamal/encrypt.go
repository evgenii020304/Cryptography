package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

func Encrypt(message, pStr, gStr, yStr string) (*EncryptResult, error) {
	if message == "" || pStr == "" || gStr == "" || yStr == "" {
		return nil, fmt.Errorf("нужны %v, %v, %v, %v", message, pStr, gStr, yStr)
	}
	p, ok := new(big.Int).SetString(pStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	g, ok := new(big.Int).SetString(gStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга g")
	}
	y, ok := new(big.Int).SetString(yStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга y")
	}

	m := new(big.Int).SetBytes([]byte(message))
	if m.Cmp(p) != -1 {
		return nil, errors.New("сообщение слишком длинное")
	}

	max := new(big.Int).Sub(p, big.NewInt(2))
	if max.Sign() <= 0 {
		return nil, errors.New("p слишком мало")
	}
	k, err := rand.Int(rand.Reader, max)
	if err != nil {
		return nil, err
	}
	k.Add(k, big.NewInt(1))

	a := new(big.Int).Exp(g, k, p)
	yk := new(big.Int).Exp(y, k, p)
	b := new(big.Int).Mod(new(big.Int).Mul(m, yk), p)

	return &EncryptResult{
		A: a.String(),
		B: b.String(),
		Steps: []Step{

		},
	}, nil
}

// Decrypt: m = b * (a^x)^{-1} mod p.
//
// TODO:
//  1. Распарсить a, b, p, x.
//  2. s = a^x mod p.
//  3. m = b * ModInverse(s, p) mod p.
//  4. plaintext = string(m.Bytes()).
//  5. Steps + return DecryptResult.
func Decrypt(aStr, bStr, pStr, xStr string) (*DecryptResult, error) {
	if aStr == "" || bStr == "" || pStr == "" || xStr == "" {
		return nil, fmt.Errorf("нужны %v, %v, %v, %v", aStr, bStr, pStr, xStr)
	}
	a, ok := new(big.Int).SetString(aStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	b, ok := new(big.Int).SetString(bStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга b")
	}
	p, ok := new(big.Int).SetString(pStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	x, ok := new(big.Int).SetString(xStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга x")
	}

	s := new(big.Int).Exp(a,x,p)
	inverse := new(big.Int).ModInverse(s, p)
	m := new(big.Int).Mul(b, .Exp(inverse, big.Int(1), p))


	return nil, errors.New("elgamal.Decrypt: not implemented")

}
