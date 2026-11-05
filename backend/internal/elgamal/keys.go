package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// GeneratePrime ищет safeprime p = 2q+1 (q простое) длины bits бит.
func GeneratePrime(bits int) (*big.Int, error) {
	for {
		q, err := rand.Prime(rand.Reader, bits-1)
		if err != nil {
			return nil, fmt.Errorf("ошибка генерации простого q в Эль-Гамале: %v", err)
		}

		p := new(big.Int).Mul(q, big.NewInt(2))
		p.Add(p, big.NewInt(1))
		if p.ProbablyPrime(32) {
			return p, nil
		}
	}
}

func Generate(bits int) (*KeyPair, error) {
	if bits < 16 {
		return nil, errors.New("bits должно быть ≥ 16")
	}

	p, err := GeneratePrime(bits)
	if err != nil {
		return nil, fmt.Errorf("ошибка GeneratePrime: %w", err)
	}

	q := new(big.Int).Sub(p, big.NewInt(1))
	q.Div(q, big.NewInt(2))

	var g *big.Int
	for {
		n, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(3)))
		if err != nil {
			return nil, err
		}

		g = new(big.Int).Add(n, big.NewInt(2)) // g ∈ [2, p−2]
		// Для p = 2q+1 примитивный корень: g² ≠ 1 и g^q ≠ 1 (mod p)
		g2 := new(big.Int).Exp(g, big.NewInt(2), p)
		gq := new(big.Int).Exp(g, q, p)
		if g2.Cmp(big.NewInt(1)) != 0 && gq.Cmp(big.NewInt(1)) != 0 {
			break
		}
	}

	x, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(3)))
	if err != nil {
		return nil, err
	}
	x.Add(x, big.NewInt(1)) // x ∈ [1, p−3]

	y := new(big.Int).Exp(g, x, p)

	return &KeyPair{
		P: p.String(),
		G: g.String(),
		X: x.String(),
		Y: y.String(),
		Steps: []Step{
			{
				Title:  "Модуль p (safeprime)",
				Detail: fmt.Sprintf("p = 2q+1 = %s (бит: %d)", p.String(), p.BitLen()),
			},
			{
				Title:  "Порядок подгруппы q",
				Detail: fmt.Sprintf("q = (p−1)/2 = %s", q.String()),
			},
			{
				Title:  "Генератор g",
				Detail: fmt.Sprintf("g = %s (проверено: g² ≢ 1, g^q ≢ 1 mod p)", g.String()),
			},
			{
				Title:  "Секретный ключ x",
				Detail: fmt.Sprintf("x ∈ (1, p−1), x = %s", x.String()),
			},
			{
				Title:  "Открытый ключ y",
				Detail: fmt.Sprintf("y = g^x mod p = %s", y.String()),
			},
		},
	}, nil
}
