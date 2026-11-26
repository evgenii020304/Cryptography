package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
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
	if m.Sign() == 0 {
		return nil, errors.New("пустое сообщение после кодирования")
	}

	// Эфемерный ключ k ∈ [1, p−2]
	max := new(big.Int).Sub(p, big.NewInt(2))
	if max.Sign() <= 0 {
		return nil, errors.New("p слишком мало")
	}
	k, err := rand.Int(rand.Reader, max)
	if err != nil {
		return nil, err
	}
	k.Add(k, big.NewInt(1))

	a := number.PowMod(g, k, p)
	yk := number.PowMod(y, k, p)
	b := new(big.Int).Mod(new(big.Int).Mul(m, yk), p)

	return &EncryptResult{
		A: a.String(),
		B: b.String(),
		Steps: []Step{
			{
				Title: "1. Кодирование сообщения",
				Detail: fmt.Sprintf(
					"Текст преобразуется в целое число (байты UTF-8 как big-endian):\n"+
						"сообщение = %q\n"+
						"m = %s\n\n"+
						"Требование: 0 < m < p, иначе нужен больший модуль или разбиение на блоки.",
					message, m.String(),
				),
			},
			{
				Title: "2. Случайный сеансовый ключ k",
				Detail: fmt.Sprintf(
					"Для КАЖДОГО сообщения берётся новый случайный k ∈ [1, p−2]:\n"+
						"k = %s\n\n"+
						"Важно: k нельзя повторять. Если два сообщения зашифрованы с одним k, "+
						"отношение m₁/m₂ раскрывается без знания секретного ключа.",
					k.String(),
				),
			},
			{
				Title: "3. Первая компонента: a = g^k mod p",
				Detail: fmt.Sprintf(
					"a = g^k mod p = %s\n\n"+
						"Это «публичная часть» сеансового ключа. "+
						"Получатель, зная секрет x, вычислит a^x = g^{kx} = y^k — ту же маску, "+
						"которую использовал отправитель.",
					a.String(),
				),
			},
			{
				Title: "4. Вторая компонента: b = m · y^k mod p",
				Detail: fmt.Sprintf(
					"b = m · y^k mod p = %s\n\n"+
						"Сообщение умножается на маску y^k = g^{xk}.\n"+
						"Шифротекст — пара (a, b).\n"+
						"Без знания x (или k) снять маску сложно.",
					b.String(),
				),
			},
		},
	}, nil
}

// Decrypt — расшифрование Эль-Гамаля:
//
//	s = a^x mod p
//	m = b · s⁻¹ mod p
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

	if p.Cmp(big.NewInt(2)) <= 0 {
		return nil, errors.New("p должно быть простым числом больше 2")
	}
	if a.Sign() <= 0 || a.Cmp(p) >= 0 {
		return nil, errors.New("a должно находиться в диапазоне 1 ≤ a < p")
	}
	if b.Sign() < 0 || b.Cmp(p) >= 0 {
		return nil, errors.New("b должно находиться в диапазоне 0 ≤ b < p")
	}
	if x.Sign() <= 0 || x.Cmp(p) >= 0 {
		return nil, errors.New("x должно находиться в диапазоне 1 ≤ x < p")
	}

	// s = a^x = (g^k)^x = g^{kx} = y^k
	s := number.PowMod(a, x, p)

	inv, err := number.ModInverse(s, p)
	if err != nil {
		return nil, errors.New("не удалось найти обратный элемент к s")
	}

	m := new(big.Int).Mod(new(big.Int).Mul(b, inv), p)
	plaintext := string(m.Bytes())

	return &DecryptResult{
		Plaintext: plaintext,
		Steps: []Step{
			{
				Title: "1. Общая маска s = a^x mod p",
				Detail: fmt.Sprintf(
					"Вычисляем s = a^x mod p = %s.\n\n"+
						"Поскольку a = g^k, получаем:\n"+
						"s = (g^k)^x = g^{kx} = y^k — ту же маску, что при шифровании.",
					s.String(),
				),
			},
			{
				Title: "2. Обратный элемент s⁻¹ mod p",
				Detail: fmt.Sprintf(
					"Находим мультипликативный обратный к s по модулю p "+
						"(расширенный алгоритм Евклида):\n"+
						"s⁻¹ ≡ %s (mod p)",
					inv.String(),
				),
			},
			{
				Title: "3. Снятие маски: m = b · s⁻¹ mod p",
				Detail: fmt.Sprintf(
					"m = b · s⁻¹ mod p = %s\n\n"+
						"Так как b = m · y^k и s = y^k, маска сокращается и остаётся исходное m.",
					m.String(),
				),
			},
			{
				Title: "4. Число → текст",
				Detail: fmt.Sprintf(
					"Байты числа m интерпретируем как строку UTF-8:\n%q",
					plaintext,
				),
			},
		},
	}, nil
}
