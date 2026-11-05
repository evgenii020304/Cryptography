package rsa

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// Generate создаёт пару ключей RSA.
// bits — размер модуля n в битах (для демо атак бери 32–64, для «нормальных» — 256+).
func Generate(bits int) (*KeyPair, error) {
	if bits < 20 {
		bits = 20
	}

	p, err := rand.Prime(rand.Reader, bits/2)
	if err != nil {
		return nil, err
	}

	q, err := rand.Prime(rand.Reader, bits/2)
	if err != nil {
		return nil, err
	}

	for p.Cmp(q) == 0 {
		q, err = rand.Prime(rand.Reader, bits/2)
		if err != nil {
			return nil, err
		}
	}

	n := new(big.Int).Mul(p, q)

	one := big.NewInt(1)
	pMinus1 := new(big.Int).Sub(p, one)
	qMinus1 := new(big.Int).Sub(q, one)
	phi := new(big.Int).Mul(pMinus1, qMinus1)

	e := big.NewInt(65537)
	if e.Cmp(phi) >= 0 {
		e = big.NewInt(3)
	}

	g := new(big.Int)
	g.GCD(nil, nil, e, phi)
	if g.Cmp(one) != 0 {
		e = big.NewInt(3)
		for {
			if e.Cmp(phi) >= 0 {
				return nil, errors.New("не удалось подобрать e < φ")
			}
			g.GCD(nil, nil, e, phi)
			if g.Cmp(one) == 0 {
				break
			}
			e.Add(e, big.NewInt(2))
		}
	}

	d := new(big.Int).ModInverse(e, phi)
	if d == nil {
		return nil, errors.New("не удалось вычислить d: нет обратного элемента")
	}

	return &KeyPair{
		N:   n.String(),
		E:   e.String(),
		D:   d.String(),
		P:   p.String(),
		Q:   q.String(),
		Phi: phi.String(),
		Steps: []Step{
			{Title: "Простые p и q", Detail: "p = " + p.String() + ", q = " + q.String()},
			{Title: "Модуль n", Detail: "n = p·q = " + n.String()},
			{Title: "Функция Эйлера", Detail: "φ(n) = (p-1)(q-1) = " + phi.String()},
			{Title: "Открытая экспонента e", Detail: "e = " + e.String()},
			{Title: "Секретная экспонента d", Detail: "d ≡ e⁻¹ (mod φ) = " + d.String()},
		},
	}, nil
}
