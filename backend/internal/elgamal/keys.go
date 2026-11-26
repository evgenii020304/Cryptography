package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// GeneratePrime ищет safeprime p = 2q + 1 заданной битовой длины.
// Safeprime удобен для Эль-Гамаля: порядок группы p−1 = 2q легко факторизуется,
// проще искать генератор и строить подгруппу простого порядка q.
func GeneratePrime(bits int) (*big.Int, error) {
	const maxAttempts = 10_000
	for attempt := 0; attempt < maxAttempts; attempt++ {
		q, err := rand.Prime(rand.Reader, bits-1)
		if err != nil {
			return nil, fmt.Errorf("генерация q: %w", err)
		}
		// p = 2q + 1
		p := new(big.Int).Lsh(q, 1)
		p.Add(p, big.NewInt(1))
		if number.IsProbablyPrime(p, 32) {
			return p, nil
		}
	}
	return nil, errors.New("не удалось найти safeprime за отведённое число попыток")
}

// Generate создаёт ключи Эль-Гамаля (p, g, x, y).
//
//  1. Простое p вида 2q+1 (safeprime).
//  2. Примитивный корень g по модулю p.
//  3. Секрет x; открытый y = g^x mod p.
func Generate(bits int) (*KeyPair, error) {
	if bits < 16 {
		return nil, errors.New("bits должно быть ≥ 16")
	}

	p, err := GeneratePrime(bits)
	if err != nil {
		return nil, fmt.Errorf("GeneratePrime: %w", err)
	}

	// q = (p−1)/2
	q := new(big.Int).Sub(p, big.NewInt(1))
	q.Rsh(q, 1)

	// Примитивный корень g ∈ [2, p−2]:
	// для p = 2q+1 достаточно g² ≢ 1 и g^q ≢ 1 (mod p).
	var g *big.Int
	for {
		n, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(3)))
		if err != nil {
			return nil, err
		}
		g = new(big.Int).Add(n, big.NewInt(2))
		g2 := number.PowMod(g, big.NewInt(2), p)
		gq := number.PowMod(g, q, p)
		if g2.Cmp(big.NewInt(1)) != 0 && gq.Cmp(big.NewInt(1)) != 0 {
			break
		}
	}

	// Секретный ключ x ∈ [1, p−2]
	x, err := rand.Int(rand.Reader, new(big.Int).Sub(p, big.NewInt(2)))
	if err != nil {
		return nil, err
	}
	x.Add(x, big.NewInt(1))

	// Открытый ключ y = g^x mod p
	y := number.PowMod(g, x, p)

	return &KeyPair{
		P: p.String(),
		G: g.String(),
		X: x.String(),
		Y: y.String(),
		Steps: []Step{
			{
				Title: "1. Модуль p (safeprime)",
				Detail: fmt.Sprintf(
					"Выбираем простое p специальной формы p = 2q + 1 (safeprime) длины %d бит.\n"+
						"Получено p = %s.\n\n"+
						"Порядок мультипликативной группы ℤ_p* равен p−1 = 2q, где q тоже простое. "+
						"Это упрощает проверку генератора и анализ стойкости (дискретное логарифмирование).",
					bits, p.String(),
				),
			},
			{
				Title: "2. Порядок q = (p − 1)/2",
				Detail: fmt.Sprintf(
					"q = %s.\n\n"+
						"Факторизация порядка группы известна: p−1 = 2·q. "+
						"Элемент g порождает всю группу ℤ_p* (является примитивным корнем), "+
						"если g² ≢ 1 (mod p) и g^q ≢ 1 (mod p).",
					q.String(),
				),
			},
			{
				Title: "3. Генератор g",
				Detail: fmt.Sprintf(
					"Случайно перебираем g ∈ [2, p−2], пока не выполнятся условия примитивного корня.\n"+
						"Найдено g = %s.\n\n"+
						"Открытый ключ строится как степень этого генератора. "+
						"Стойкость схемы опирается на сложность задачи дискретного логарифма: "+
						"по известным (p, g, y) вычислить x = log_g y.",
					g.String(),
				),
			},
			{
				Title: "4. Секретный ключ x",
				Detail: fmt.Sprintf(
					"Выбираем случайный секрет x ∈ [1, p−2]:\n"+
						"x = %s\n\n"+
						"Его знает только владелец ключа. По открытым данным восстановить x "+
						"эквивалентно решению дискретного логарифма в ℤ_p*.",
					x.String(),
				),
			},
			{
				Title: "5. Открытый ключ y = g^x mod p",
				Detail: fmt.Sprintf(
					"y = g^x mod p = %s\n\n"+
						"Публикуется тройка (p, g, y).\n"+
						"Секретный ключ — число x.\n"+
						"Шифрование использует y, расшифрование — x.",
					y.String(),
				),
			},
		},
	}, nil
}
