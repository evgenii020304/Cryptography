package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// Encrypt — шифрование Эль-Гамаля.
//
// Для каждого сообщения выбирается новый случайный k:
//
//	a = g^k mod p
//	b = m · y^k mod p
//
// Шифротекст — пара (a, b). Повтор k для разных сообщений опасен.
func Encrypt(message, pStr, gStr, yStr string) (*EncryptResult, error) {
	if message == "" || pStr == "" || gStr == "" || yStr == "" {
		return nil, errors.New("нужны message, p, g, y")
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
	if m.Cmp(p) >= 0 {
		return nil, errors.New("сообщение слишком длинное для p (увеличьте bits)")
	}

	// эфемерный ключ k ∈ [1, p−2]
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
			{
				Title: "Кодирование сообщения",
				Detail: fmt.Sprintf(
					"Текст %q → целое m = %s. Нужно m < p, иначе сообщение не влезает в один блок.",
					message, m.String(),
				),
			},
			{
				Title: "Случайный сеансовый ключ k",
				Detail: fmt.Sprintf(
					"Для КАЖДОГО сообщения берём новый k ∈ [1, p−2]: k = %s. "+
						"Если k повторить для двух сообщений, отношение m1/m2 раскрывается.",
					k.String(),
				),
			},
			{
				Title: "a = g^k mod p",
				Detail: fmt.Sprintf(
					"Первая компонента шифротекста: a = g^k mod p = %s. "+
						"Получатель вычислит a^x = g^{kx} = y^k и снимет «маску».",
					a.String(),
				),
			},
			{
				Title: "b = m · y^k mod p",
				Detail: fmt.Sprintf(
					"Вторая компонента: b = m · y^k mod p = %s. "+
						"Сообщение умножено на маску y^k = g^{xk}. Шифротекст — пара (a, b).",
					b.String(),
				),
			},
		},
	}, nil
}

// Decrypt — расшифрование: m = b · (a^x)^{-1} mod p.
func Decrypt(aStr, bStr, pStr, xStr string) (*DecryptResult, error) {
	if aStr == "" || bStr == "" || pStr == "" || xStr == "" {
		return nil, errors.New("нужны a, b, p, x")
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

	// s = a^x = (g^k)^x = y^k
	s := new(big.Int).Exp(a, x, p)
	inv := new(big.Int).ModInverse(s, p)
	if inv == nil {
		return nil, errors.New("нет обратного к s по модулю p")
	}
	m := new(big.Int).Mul(b, inv)
	m.Mod(m, p)
	plaintext := string(m.Bytes())

	return &DecryptResult{
		Plaintext: plaintext,
		Steps: []Step{
			{
				Title: "Общая маска s = a^x mod p",
				Detail: fmt.Sprintf(
					"С секретом x считаем s = a^x mod p = %s. "+
						"Так как a = g^k, получаем s = g^{kx} = y^k — ту же маску, что при шифровании.",
					s.String(),
				),
			},
			{
				Title: "Снятие маски m = b · s⁻¹ mod p",
				Detail: fmt.Sprintf(
					"b = m · y^k, поэтому m = b · s⁻¹ mod p = %s. Обратный к s найден через ModInverse.",
					m.String(),
				),
			},
			{
				Title:  "Число → текст",
				Detail: fmt.Sprintf("Байты m → строка: %q.", plaintext),
			},
		},
	}, nil
}
