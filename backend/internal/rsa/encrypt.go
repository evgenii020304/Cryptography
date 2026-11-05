package rsa

import (
	"errors"
	"fmt"
	"math/big"
)

// Encrypt реализует шифрование RSA: c = m^e mod n.
//
// message кодируется в целое m байтами UTF-8 (big-endian).
// Требование: 0 ≤ m < n, иначе сообщение не влезает в один блок.
func Encrypt(message, nStr, eStr string) (*EncryptResult, error) {
	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга n")
	}
	e, ok := new(big.Int).SetString(eStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга e")
	}

	// текст → число
	m := new(big.Int).SetBytes([]byte(message))
	if m.Cmp(n) >= 0 {
		return nil, errors.New("сообщение слишком длинное для n (увеличьте bits при генерации ключей)")
	}

	// модульное возведение в степень
	c := new(big.Int).Exp(m, e, n)

	return &EncryptResult{
		Ciphertext: c.String(),
		Steps: []Step{
			{
				Title: "Кодирование сообщения",
				Detail: fmt.Sprintf(
					"Байты сообщения %q интерпретируем как целое число (big-endian): m = %s.",
					message, m.String(),
				),
			},
			{
				Title: "Проверка m < n",
				Detail: fmt.Sprintf(
					"Для корректного RSA-блока нужно 0 ≤ m < n. Здесь m = %s, n = %s → условие выполнено.",
					m.String(), n.String(),
				),
			},
			{
				Title: "Шифрование c = m^e mod n",
				Detail: fmt.Sprintf(
					"Возводим m в степень открытой экспоненты e = %s по модулю n: c = %s. "+
						"Без знания d (или факторизации n) восстановить m из c сложно.",
					e.String(), c.String(),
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

	// m = c^d mod n
	m := new(big.Int).Exp(c, d, n)
	plaintext := string(m.Bytes())

	return &DecryptResult{
		Plaintext: plaintext,
		Steps: []Step{
			{
				Title:  "Шифротекст как число",
				Detail: fmt.Sprintf("c = %s (0 ≤ c < n).", c.String()),
			},
			{
				Title: "Расшифрование m = c^d mod n",
				Detail: fmt.Sprintf(
					"Используем секретную экспоненту d = %s: m = c^d mod n = %s. "+
						"По теореме Эйлера / следствию для RSA: (m^e)^d ≡ m (mod n).",
					d.String(), m.String(),
				),
			},
			{
				Title: "Число → текст",
				Detail: fmt.Sprintf(
					"Байты m интерпретируем как строку: %q.",
					plaintext,
				),
			},
		},
	}, nil
}
