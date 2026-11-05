package polynomial

import (
	"errors"
	"fmt"
)

// Encrypt: c(x) = r(x)·h(x) + m(x) в кольце Z_q[x]/(x^n − 1).
//
// m — сообщение как многочлен с малыми коэффициентами;
// r — случайный «шум» с малыми коэффициентами.
func Encrypt(message string, n, q int, h []int) (*EncryptResult, error) {
	if message == "" || n <= 0 || len(h) == 0 {
		return nil, errors.New("нужны message, n, h")
	}

	// сообщение → коэффициенты 0..2
	m := make([]int, n)
	for i := 0; i < len(message) && i < n; i++ {
		m[i] = int(message[i]) % 3
	}

	r, err := randSmall(n, 1)
	if err != nil {
		return nil, err
	}

	rh := Mul(r, h, n, q)
	c := make([]int, n)
	for i := 0; i < n; i++ {
		mi := 0
		if i < len(m) {
			mi = m[i]
		}
		c[i] = modQ(rh[i]+mi, q)
	}

	return &EncryptResult{
		Cipher: c,
		Steps: []Step{
			{
				Title: "Кодирование сообщения в m(x)",
				Detail: fmt.Sprintf(
					"Каждый символ даёт малый коэффициент (mod 3), длина ≤ n. m(x) = %s.",
					ToString(m),
				),
			},
			{
				Title: "Случайный шум r(x)",
				Detail: fmt.Sprintf(
					"r с коэффициентами −1,0,1: r(x) = %s. Скрывает m в сумме r·h + m.",
					ToString(r),
				),
			},
			{
				Title: "Шифротекст c = r·h + m",
				Detail: fmt.Sprintf(
					"Умножение в кольце (свёртка mod x^n−1), затем сложение с m по модулю q. "+
						"c(x) = %s. Без секрета f отделить m от шума сложно (идея решёточных схем).",
					ToString(c),
				),
			},
		},
	}, nil
}

// Decrypt (демо): a = f·c, центрирование коэффициентов в (−q/2, q/2].
// В полной NTRU при правильных параметрах a ≈ m после центрирования.
func Decrypt(cipher []int, n, q int, f []int) (*DecryptResult, error) {
	if len(cipher) == 0 || len(f) == 0 {
		return nil, errors.New("нужны cipher и f")
	}

	fc := Mul(f, cipher, n, q)
	centered := make([]int, n)
	for i := 0; i < n && i < len(fc); i++ {
		v := modQ(fc[i], q)
		if v > q/2 {
			v -= q
		}
		centered[i] = v
	}

	chars := make([]byte, 0, n)
	for _, v := range centered {
		c := abs(v) % 128
		if c >= 32 && c < 127 {
			chars = append(chars, byte(c))
		}
	}
	plain := string(chars)
	if plain == "" {
		plain = ToString(centered)
	}

	return &DecryptResult{
		Coeffs: centered, Plaintext: plain,
		Steps: []Step{
			{
				Title: "Умножение на секрет: a = f · c",
				Detail: fmt.Sprintf(
					"В кольце a(x) = f(x)·c(x) = %s. В идеале «шумные» члены сокращаются/остаются малыми, а сообщение проявляется.",
					ToString(fc),
				),
			},
			{
				Title: "Центрирование коэффициентов",
				Detail: fmt.Sprintf(
					"Представители вычетов переносим в интервал (−q/2, q/2]: %v. "+
						"Так отличают «маленькие» коэффициенты сообщения от больших случайных.",
					centered,
				),
			},
			{
				Title: "Интерпретация результата",
				Detail: fmt.Sprintf(
					"Демо-вывод (не полноценная NTRU-расшифровка): %q. "+
						"Для портфолио важен сам конвейер ring ops + центрирование.",
					plain,
				),
			},
		},
	}, nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
