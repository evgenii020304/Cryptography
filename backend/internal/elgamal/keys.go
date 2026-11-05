package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// GeneratePrime ищет safeprime p = 2q + 1 заданной битовой длины.
// Safeprime удобен для Эль-Гамаля: порядок группы p−1 = 2q легко факторизуется,
// проще искать генератор и строить подгруппу простого порядка q.
func GeneratePrime(bits int) (*big.Int, error) {
	for {
		q, err := rand.Prime(rand.Reader, bits-1)
		if err != nil {
			return nil, fmt.Errorf("генерация q: %w", err)
		}
		// p = 2q + 1
		p := new(big.Int).Lsh(q, 1)
		p.Add(p, big.NewInt(1))
		if p.ProbablyPrime(32) {
			return p, nil
		}
	}
}

// Generate создаёт ключи Эль-Гамаля (p, g, x, y).
//
//  1. Простое p вида 2q+1.
//  2. Примитивный корень g по модулю p (проверка g² ≢ 1, g^q ≢ 1).
//  3. Секрет x; открытый y = g^x mod p.
func Generate(bits int) (*KeyPair, error) {
	if bits < 16 {
		return nil, errors.New("bits должно быть ≥ 16")
	}

	p, err := GeneratePrime(bits)
	if err != nil {
		return nil, fmt.Errorf("GeneratePrime: %w", err)
	}

	// q = (p−1)/2 — простое слагаемое порядка группы
	q := new(big.Int).Sub(p, big.NewInt(1))
	q.Rsh(q, 1)

	// ищем примитивный корень g ∈ [2, p−2]
	var g *big.Int
	for {
		n, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(3)))
		if err != nil {
			return nil, err
		}
		g = new(big.Int).Add(n, big.NewInt(2))
		// для p = 2q+1 достаточно: g² ≠ 1 и g^q ≠ 1 (mod p)
		g2 := new(big.Int).Exp(g, big.NewInt(2), p)
		gq := new(big.Int).Exp(g, q, p)
		if g2.Cmp(big.NewInt(1)) != 0 && gq.Cmp(big.NewInt(1)) != 0 {
			break
		}
	}

	// секретный ключ x ∈ [1, p−3]
	x, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(3)))
	if err != nil {
		return nil, err
	}
	x.Add(x, big.NewInt(1))

	// открытый ключ y = g^x mod p
	y := new(big.Int).Exp(g, x, p)

	return &KeyPair{
		P: p.String(),
		G: g.String(),
		X: x.String(),
		Y: y.String(),
		Steps: []Step{
			{
				Title: "Модуль p (safeprime)",
				Detail: fmt.Sprintf(
					"Ищем простое p = 2q+1 длины %d бит. Получено p = %s. "+
						"Группа Z_p* имеет порядок p−1 = 2q, где q тоже простое — удобно для дискретного логарифма.",
					bits, p.String(),
				),
			},
			{
				Title: "Порядок q = (p−1)/2",
				Detail: fmt.Sprintf(
					"q = %s. Любой элемент g с g² ≢ 1 и g^q ≢ 1 (mod p) порождает всю Z_p* (примитивный корень).",
					q.String(),
				),
			},
			{
				Title: "Генератор g",
				Detail: fmt.Sprintf(
					"Случайно перебираем g ∈ [2, p−2], пока не выполняются условия примитивного корня. "+
						"Найдено g = %s. Стойкость схемы — сложность нахождения x = log_g y в Z_p*.",
					g.String(),
				),
			},
			{
				Title: "Секретный ключ x",
				Detail: fmt.Sprintf(
					"Выбираем случайный x ∈ (1, p−1): x = %s. Его знает только владелец ключа.",
					x.String(),
				),
			},
			{
				Title: "Открытый ключ y = g^x mod p",
				Detail: fmt.Sprintf(
					"y = g^x mod p = %s. Публикуется тройка (p, g, y). По y вычислить x — задача дискретного логарифма.",
					y.String(),
				),
			},
		},
	}, nil
}
