package rsa

import (
	"errors"
	"fmt"
	"math/big"
)

// Encrypt реализует шифрование RSA: c = m^e mod n.
// Сообщение кодируется в целое число m байтами UTF-8 (big-endian).
func Encrypt(message, nStr, eStr string) (*EncryptResult, error) {
	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга n")
	}
	e, ok := new(big.Int).SetString(eStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга e")
	}
	if n.Cmp(big.NewInt(1)) <= 0 {
		return nil, errors.New("n должно быть больше 1")
	}
	if e.Sign() <= 0 {
		return nil, errors.New("e должно быть положительным")
	}

	m := new(big.Int).SetBytes([]byte(message))

	// Для одного блока RSA требуется 0 ≤ m < n.
	if m.Sign() < 0 || m.Cmp(n) >= 0 {
		return nil, errors.New("сообщение слишком длинное для n: должно выполняться m < n")
	}

	c := new(big.Int).Exp(m, e, n)

	return &EncryptResult{
		Ciphertext: c.String(),
		Steps: []Step{
			{
				Title: "1. Кодирование сообщения в число",
				Detail: fmt.Sprintf(
					"Текст преобразуется в целое число: байты UTF-8 интерпретируются как big-endian.\n"+
						"Исходное сообщение: %q\n"+
						"Полученное число: m = %s\n"+
						"Это классический «учебный» способ; в реальных системах используют padding (OAEP и т.п.).",
					message, m.String(),
				),
			},
			{
				Title: "2. Проверка условия 0 ≤ m < n",
				Detail: fmt.Sprintf(
					"RSA работает с числами строго меньше модуля. Если m ≥ n, сообщение нужно разбивать на блоки или увеличивать ключ.\n"+
						"Здесь m = %s, n = %s — условие выполнено.",
					m.String(), n.String(),
				),
			},
			{
				Title: "3. Шифрование: c = m^e mod n",
				Detail: fmt.Sprintf(
					"Основная операция RSA — модульное возведение в степень:\n"+
						"c ≡ m^e (mod n)\n"+
						"Подставляем значения:\n"+
						"m = %s\n"+
						"e = %s (открытая экспонента)\n"+
						"n = %s\n"+
						"Результат: ciphertext c = %s\n"+
						"Вычислить c, зная только открытый ключ (n, e), легко. Восстановить m без знания d (или факторизации n) — сложно.",
					m.String(), e.String(), n.String(), c.String(),
				),
			},
		},
	}, nil
}

// Decrypt реализует расшифрование RSA: m = c^d mod n.
func Decrypt(ciphertext, nStr, dStr string) (*DecryptResult, error) {
	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга n")
	}
	d, ok := new(big.Int).SetString(dStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга d")
	}
	c, ok := new(big.Int).SetString(ciphertext, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга ciphertext")
	}
	if n.Cmp(big.NewInt(1)) <= 0 {
		return nil, errors.New("n должно быть больше 1")
	}
	if d.Sign() <= 0 {
		return nil, errors.New("d должно быть положительным")
	}
	if c.Sign() < 0 {
		return nil, errors.New("ciphertext не может быть отрицательным")
	}
	if c.Cmp(n) >= 0 {
		return nil, errors.New("ciphertext должно быть меньше n")
	}

	m := new(big.Int).Exp(c, d, n)
	plaintext := string(m.Bytes())

	return &DecryptResult{
		Plaintext: plaintext,
		Steps: []Step{
			{
				Title: "1. Шифротекст как число",
				Detail: fmt.Sprintf(
					"Шифротекст уже представлен целым числом c.\n"+
						"c = %s\n"+
						"Проверка диапазона: 0 ≤ c < n = %s — выполнена.",
					c.String(), n.String(),
				),
			},
			{
				Title: "2. Расшифрование: m = c^d mod n",
				Detail: fmt.Sprintf(
					"Владелец секретного ключа возводит шифротекст в степень d:\n"+
						"m ≡ c^d (mod n)\n"+
						"По теореме Эйлера (и поскольку e·d ≡ 1 mod φ(n)) это восстанавливает исходное m:\n"+
						"c^d ≡ (m^e)^d ≡ m^(e·d) ≡ m^(k·φ(n)+1) ≡ m (mod n)\n"+
						"Используем d = %s.\n"+
						"Получено m = %s.",
					d.String(), m.String(),
				),
			},
			{
				Title: "3. Преобразование числа обратно в текст",
				Detail: fmt.Sprintf(
					"Байты числа m (big-endian) интерпретируются как строка UTF-8:\n"+
						"plaintext = %q",
					plaintext,
				),
			},
		},
	}, nil
}
