package rsa

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// Generate создаёт пару ключей RSA (открытая экспонента по умолчанию 65537).
func Generate(bits int) (*KeyPair, error) {
	return GenerateWithE(bits, 0)
}

// GenerateWithE — как Generate, но можно зафиксировать e (например 3 для атаки Хостада).
// preferE == 0 означает «выбрать автоматически» (65537, иначе 3 / нечётные).
func GenerateWithE(bits int, preferE int) (*KeyPair, error) {
	if bits < 20 {
		bits = 20
	}

	primeBits := bits / 2
	one := big.NewInt(1)
	three := big.NewInt(3)

	var p, q, n, phi *big.Int
	var err error

	for attempt := 0; attempt < 80; attempt++ {
		p, err = rand.Prime(rand.Reader, primeBits)
		if err != nil {
			return nil, fmt.Errorf("генерация p: %w", err)
		}
		q, err = rand.Prime(rand.Reader, primeBits)
		if err != nil {
			return nil, fmt.Errorf("генерация q: %w", err)
		}
		for p.Cmp(q) == 0 {
			q, err = rand.Prime(rand.Reader, primeBits)
			if err != nil {
				return nil, fmt.Errorf("повторная генерация q: %w", err)
			}
		}

		n = new(big.Int).Mul(p, q)
		pMinusOne := new(big.Int).Sub(p, one)
		qMinusOne := new(big.Int).Sub(q, one)
		phi = new(big.Int).Mul(pMinusOne, qMinusOne)

		if preferE == 3 {
			// gcd(3, φ)=1 ⇔ 3 не делит φ ⇔ p,q ≢ 1 (mod 3)
			if new(big.Int).Mod(phi, three).Sign() == 0 {
				continue
			}
		}
		break
	}

	pMinusOne := new(big.Int).Sub(p, one)
	qMinusOne := new(big.Int).Sub(q, one)

	var e *big.Int
	if preferE > 0 {
		e = big.NewInt(int64(preferE))
		if e.Cmp(phi) >= 0 {
			return nil, fmt.Errorf("e = %d ≥ φ(n); увеличьте bits", preferE)
		}
		g, _, _ := number.ExtendedGCD(e, phi)
		if g.Cmp(one) != 0 {
			return nil, fmt.Errorf("e = %d не взаимно просто с φ(n); повторите генерацию", preferE)
		}
	} else {
		// Стандарт: 65537, иначе 3 или следующие нечётные.
		e = big.NewInt(65537)
		if e.Cmp(phi) >= 0 {
			e = big.NewInt(3)
		}
		g, _, _ := number.ExtendedGCD(e, phi)
		if g.Cmp(one) != 0 {
			e = big.NewInt(3)
			for e.Cmp(phi) < 0 {
				g, _, _ = number.ExtendedGCD(e, phi)
				if g.Cmp(one) == 0 {
					break
				}
				e.Add(e, big.NewInt(2))
			}
			if e.Cmp(phi) >= 0 {
				return nil, errors.New("не удалось подобрать e, взаимно простое с φ(n)")
			}
		}
	}

	// e·x + φ(n)·y = 1 ⇒ d = x mod φ(n).
	g, x, _ := number.ExtendedGCD(e, phi)
	if g.Cmp(one) != 0 {
		return nil, errors.New("обратный элемент не существует: e и φ(n) не взаимно просты")
	}
	d := new(big.Int).Mod(x, phi)

	return &KeyPair{
		N:   n.String(),
		E:   e.String(),
		D:   d.String(),
		P:   p.String(),
		Q:   q.String(),
		Phi: phi.String(),
		Steps: []Step{
			{
				Title: "1. Выбор простых чисел p и q",
				Detail: fmt.Sprintf(
					"Безопасность RSA опирается на сложность факторизации произведения двух больших простых. "+
						"Генерируем два различных простых числа примерно по %d бит каждое:\n"+
						"p = %s\n"+
						"q = %s\n"+
						"Они должны быть различны и достаточно близки по размеру, чтобы n получился нужной битовой длины.",
					primeBits, p.String(), q.String(),
				),
			},
			{
				Title: "2. Вычисление модуля n = p · q",
				Detail: fmt.Sprintf(
					"Модуль n — это открытый параметр системы. Все операции шифрования и расшифрования выполняются по модулю n:\n"+
						"n = p · q = %s · %s = %s\n"+
						"Зная только n, вычислительно сложно восстановить p и q (при достаточной битовой длине).",
					p.String(), q.String(), n.String(),
				),
			},
			{
				Title: "3. Функция Эйлера φ(n)",
				Detail: fmt.Sprintf(
					"Функция Эйлера φ(n) показывает количество чисел, меньших n и взаимно простых с n. "+
						"Для n = p·q она вычисляется просто:\n"+
						"φ(n) = (p − 1)·(q − 1) = %s · %s = %s\n"+
						"Знание φ(n) эквивалентно знанию факторизации n и позволяет найти секретную экспоненту d.",
					pMinusOne.String(), qMinusOne.String(), phi.String(),
				),
			},
			{
				Title: "4. Выбор открытой экспоненты e",
				Detail: fmt.Sprintf(
					"Открытая экспонента e должна быть взаимно простой с φ(n) (то есть gcd(e, φ(n)) = 1). "+
						"Это гарантирует существование обратного элемента d.\n"+
						"Обычно берут небольшое число Ферма: e = 65537 (быстрое возведение в степень).\n"+
						"В данном случае выбрано e = %s.\n"+
						"Проверка расширенным алгоритмом Евклида: gcd(%s, φ(n)) = 1 — условие выполнено.",
					e.String(), e.String(),
				),
			},
			{
				Title: "5. Вычисление секретной экспоненты d",
				Detail: fmt.Sprintf(
					"Секретная экспонента d — это мультипликативный обратный к e по модулю φ(n):\n"+
						"d ≡ e⁻¹ (mod φ(n))\n"+
						"То есть должно выполняться e · d ≡ 1 (mod φ(n)).\n"+
						"Находим d с помощью расширенного алгоритма Евклида: он возвращает x и y, "+
						"для которых e·x + φ(n)·y = 1. Затем берём d = x mod φ(n).\n"+
						"Получено d = %s.\n"+
						"Пара (n, e) — открытый ключ, (n, d) — секретный ключ.",
					d.String(),
				),
			},
		},
	}, nil
}
