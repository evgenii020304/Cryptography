package rsa

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// Generate создаёт пару ключей RSA.
//
// bits — желаемый размер модуля n в битах.
// Для атак (factor/fermat) удобны 32–48 бит; для «обычного» шифра — 128+.
//
// Алгоритм:
//  1. Два простых p, q длины bits/2.
//  2. n = p·q, φ(n) = (p−1)(q−1).
//  3. e взаимно просто с φ (часто 65537).
//  4. d ≡ e⁻¹ (mod φ) — секретная экспонента.
func Generate(bits int) (*KeyPair, error) {
	if bits < 20 {
		bits = 20
	}

	// --- шаг 1: простые p и q ---
	p, err := rand.Prime(rand.Reader, bits/2)
	if err != nil {
		return nil, fmt.Errorf("генерация p: %w", err)
	}
	q, err := rand.Prime(rand.Reader, bits/2)
	if err != nil {
		return nil, fmt.Errorf("генерация q: %w", err)
	}
	// гарантируем p ≠ q
	for p.Cmp(q) == 0 {
		q, err = rand.Prime(rand.Reader, bits/2)
		if err != nil {
			return nil, fmt.Errorf("генерация q: %w", err)
		}
	}

	// --- шаг 2: модуль и функция Эйлера ---
	n := new(big.Int).Mul(p, q)
	one := big.NewInt(1)
	phi := new(big.Int).Mul(
		new(big.Int).Sub(p, one),
		new(big.Int).Sub(q, one),
	)

	// --- шаг 3: открытая экспонента e ---
	// 65537 = 2^16+1 — стандартный выбор (быстрое возведение в степень).
	e := big.NewInt(65537)
	if e.Cmp(phi) >= 0 {
		// на очень маленьких φ начинаем с 3
		e = big.NewInt(3)
	}
	g := new(big.Int)
	g.GCD(nil, nil, e, phi)
	if g.Cmp(one) != 0 {
		// подбираем нечётный e, взаимно простой с φ
		e = big.NewInt(3)
		for {
			if e.Cmp(phi) >= 0 {
				return nil, errors.New("не удалось подобрать e < φ(n)")
			}
			g.GCD(nil, nil, e, phi)
			if g.Cmp(one) == 0 {
				break
			}
			e.Add(e, big.NewInt(2))
		}
	}

	// --- шаг 4: d = e⁻¹ mod φ ---
	d := new(big.Int).ModInverse(e, phi)
	if d == nil {
		return nil, errors.New("не удалось вычислить d: нет обратного к e по модулю φ")
	}

	return &KeyPair{
		N:   n.String(),
		E:   e.String(),
		D:   d.String(),
		P:   p.String(),
		Q:   q.String(),
		Phi: phi.String(),
		Steps: []Step{
			{
				Title: "Выбор простых p и q",
				Detail: fmt.Sprintf(
					"Случайно генерируем два различных простых числа длины ~%d бит: p = %s, q = %s. "+
						"Секретность RSA опирается на сложность факторизации n = p·q.",
					bits/2, p.String(), q.String(),
				),
			},
			{
				Title: "Модуль n = p · q",
				Detail: fmt.Sprintf(
					"n = %s · %s = %s. Открытый ключ содержит n; разложить n на p и q при больших битах практически невозможно.",
					p.String(), q.String(), n.String(),
				),
			},
			{
				Title: "Функция Эйлера φ(n)",
				Detail: fmt.Sprintf(
					"φ(n) = (p−1)(q−1) = %s · %s = %s. "+
						"φ(n) — число целых в 1..n−1, взаимно простых с n. Нужна, чтобы найти d.",
					new(big.Int).Sub(p, one).String(),
					new(big.Int).Sub(q, one).String(),
					phi.String(),
				),
			},
			{
				Title: "Открытая экспонента e",
				Detail: fmt.Sprintf(
					"Выбираем e так, чтобы 1 < e < φ(n) и gcd(e, φ(n)) = 1. "+
						"Взято e = %s (проверка: gcd(e, φ) = 1). Пара (n, e) — открытый ключ.",
					e.String(),
				),
			},
			{
				Title: "Секретная экспонента d",
				Detail: fmt.Sprintf(
					"d ≡ e⁻¹ (mod φ(n)), то есть e·d ≡ 1 (mod φ). "+
						"Вычислено расширенным алгоритмом Евклида: d = %s. Секретный ключ — d (часто хранят и p, q).",
					d.String(),
				),
			},
		},
	}, nil
}
