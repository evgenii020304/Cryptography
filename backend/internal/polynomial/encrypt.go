package polynomial

import (
	"errors"
	"fmt"
	"math/big"
)

// Encrypt: c(x) = r(x)·h(x) + m(x) в Z_q[x]/(x^n − 1).
//
// Сообщение кодируется в m(x) по основанию 3: байты текста → целое M,
// затем M = Σ m_i·3^i, где 0 ≤ m_i ≤ 2. Поэтому M должно быть < 3^n.
// r — случайный «шум» с коэффициентами {−1,0,1}.
func Encrypt(message string, n, q int, h []int) (*EncryptResult, error) {
	if message == "" {
		return nil, errors.New("пустое сообщение")
	}
	if n <= 0 || q < 3 {
		return nil, errors.New("некорректные параметры n/q")
	}
	if len(h) != n {
		return nil, errors.New("длина открытого ключа h не совпадает с n")
	}

	// текст → целое → коэффициенты по основанию 3
	mInt := new(big.Int).SetBytes([]byte(message))
	limit := new(big.Int).Exp(big.NewInt(3), big.NewInt(int64(n)), nil)
	if mInt.Cmp(limit) >= 0 {
		return nil, fmt.Errorf(
			"сообщение не влезает в кольцо: M = %s ≥ 3^%d = %s. "+
				"Увеличьте n (ёмкость n·log2(3) ≈ %.1f бит) или укоротите текст",
			mInt.String(), n, limit.String(), float64(n)*1.585,
		)
	}

	m := intToDigits(mInt, n)

	r, err := randSmall(n, 1)
	if err != nil {
		return nil, err
	}

	rh := Mul(r, h, n, q)
	c := make([]int, n)
	for i := 0; i < n; i++ {
		c[i] = modQ(rh[i]+m[i], q)
	}

	return &EncryptResult{
		Cipher: c,
		Steps: []Step{
			{
				Title: "1. Кодирование сообщения в многочлен m(x)",
				Detail: fmt.Sprintf(
					"Текст преобразуется в целое число (байты UTF-8 как big-endian), затем раскладывается по основанию 3.\n"+
						"Исходное сообщение: %q\n"+
						"Число M = %s\n"+
						"Многочлен m(x) = %s\n"+
						"(коэффициенты только 0, 1 или 2; ёмкость кольца — 3^%d).\n"+
						"Если M ≥ 3^n, сообщение не помещается — нужно увеличить n или укоротить текст.",
					message, mInt.String(), ToString(m), n,
				),
			},
			{
				Title: "2. Случайный шум r(x)",
				Detail: fmt.Sprintf(
					"Для каждого сообщения берётся новый малый многочлен r с коэффициентами −1, 0, 1:\n"+
						"r(x) = %s\n\n"+
						"Шум скрывает сообщение: без секретного f отделить r·h от m практически нельзя.\n"+
						"Повтор одного и того же r для разных сообщений ослабляет схему.",
					ToString(r),
				),
			},
			{
				Title: "3. Шифротекст: c = r·h + m",
				Detail: fmt.Sprintf(
					"Умножение и сложение выполняются в кольце Z_%d[x]/(x^%d − 1):\n"+
						"• умножение — циклическая свёртка (x^n ≡ 1);\n"+
						"• коэффициенты приводятся по модулю q = %d.\n\n"+
						"c(x) = r(x)·h(x) + m(x) = %s\n\n"+
						"Открытый ключ h известен всем; секрет f нужен только при расшифровании.",
					q, n, q, ToString(c),
				),
			},
		},
	}, nil
}

// Decrypt: a = f·c = p·r·g + f·m (mod q). Так как |a| < q/2, центрирование
// восстанавливает a как целое; далее p·r·g ≡ 0 (mod p), f ≡ 1 (mod p),
// поэтому a ≡ m (mod 3).
func Decrypt(cipher []int, n, q int, f []int) (*DecryptResult, error) {
	if len(cipher) != n {
		return nil, errors.New("длина шифротекста не совпадает с n")
	}
	if len(f) != n {
		return nil, errors.New("длина секретного ключа f не совпадает с n")
	}

	fc := Mul(f, cipher, n, q)
	digits := make([]int, n)
	centered := make([]int, n)
	for i := 0; i < n; i++ {
		v := modQ(fc[i], q)
		if v > q/2 {
			v -= q
		}
		centered[i] = v
		digits[i] = modQ(v, 3)
	}

	mInt := digitsToInt(digits)
	plaintext := string(mInt.Bytes())

	return &DecryptResult{
		Coeffs: digits, Plaintext: plaintext,
		Steps: []Step{
			{
				Title: "1. Умножение на секретный ключ: a = f · c",
				Detail: fmt.Sprintf(
					"Владелец f вычисляет в кольце:\n"+
						"a(x) = f(x)·c(x) (mod q, x^n − 1).\n\n"+
						"Подставляя c = r·h + m и h = 3·g·f⁻¹, получаем:\n"+
						"a = f·(r·h + m) = 3·r·g + f·m.\n\n"+
						"Результат по модулю q: a(x) = %s.",
					ToString(fc),
				),
			},
			{
				Title: "2. Центрирование коэффициентов",
				Detail: fmt.Sprintf(
					"Вычеты 0…q−1 переносим в симметричный интервал (−q/2, q/2]:\n"+
						"%v\n\n"+
						"При q > 18n+4 шум 3·r·g + f·m не выходит за этот интервал,\n"+
						"поэтому «заворота» по модулю нет — мы восстановили точные целые коэффициенты a.",
					centered,
				),
			},
			{
				Title: "3. Приведение по модулю 3 → сообщение",
				Detail: fmt.Sprintf(
					"По построению f ≡ 1 (mod 3), а 3·r·g ≡ 0 (mod 3).\n"+
						"Следовательно a ≡ m (mod 3).\n\n"+
						"m(x) = %s\n"+
						"Собираем число M = Σ m_i·3^i = %s\n"+
						"Байты M (big-endian) дают исходный текст: %q",
					ToString(digits), mInt.String(), plaintext,
				),
			},
		},
	}, nil
}

// intToDigits раскладывает M в n троичных цифр (младшая — первой).
func intToDigits(m *big.Int, n int) []int {
	digits := make([]int, n)
	cur := new(big.Int).Set(m)
	three := big.NewInt(3)
	rem := new(big.Int)
	for i := 0; i < n; i++ {
		cur.QuoRem(cur, three, rem)
		digits[i] = int(rem.Int64())
	}
	return digits
}

// digitsToInt собирает M = Σ d_i·3^i.
func digitsToInt(digits []int) *big.Int {
	m := new(big.Int)
	pow := big.NewInt(1)
	three := big.NewInt(3)
	for _, d := range digits {
		m.Add(m, new(big.Int).Mul(big.NewInt(int64(d)), pow))
		pow.Mul(pow, three)
	}
	return m
}
