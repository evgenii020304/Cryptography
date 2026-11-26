package polynomial

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// randSmall возвращает многочлен длины n с коэффициентами из {−bound, …, bound}.
func randSmall(n, bound int) ([]int, error) {
	out := make([]int, n)
	span := big.NewInt(int64(2*bound + 1))
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, span)
		if err != nil {
			return nil, err
		}
		out[i] = int(v.Int64()) - bound
	}
	return out, nil
}

func isPrimeInt(v int) bool {
	if v < 2 {
		return false
	}
	return big.NewInt(int64(v)).ProbablyPrime(20)
}

// Generate создаёт ключи NTRU-подобной схемы в кольце
//
//	R = Z_q[x] / (x^n − 1),   p = 3.
//
// Секретный ключ: f = 1 + 3F, где F имеет коэффициенты {−1,0,1};
// поэтому f ≡ 1 (mod 3), а коэффициенты f малы.
// Открытый ключ: h = 3 · g · f⁻¹ mod q, где g — случайный малый многочлен.
// Множитель p = 3 нужен, чтобы при расшифровании член p·r·g исчезал mod p.
//
// Параметры подобраны так, чтобы шум при расшифровании
// не выходил за интервал (−q/2, q/2):
//
//	|p·r·g + f·m| ≤ 3n + (6n + 2) = 9n + 2 < q/2,
//
// откуда требование q > 18n + 4 (q — простое).
func Generate(n, q int) (*KeyPair, error) {
	if n < 2 {
		return nil, errors.New("n должно быть ≥ 2")
	}
	if q < 3 {
		return nil, errors.New("q должно быть ≥ 3")
	}
	if !isPrimeInt(q) {
		return nil, fmt.Errorf("q = %d должно быть простым: в GF(q)[x] нужен обратный к старшему коэффициенту", q)
	}
	if q <= 18*n+4 {
		return nil, fmt.Errorf(
			"q = %d слишком мало для n = %d: для корректной расшифровки нужно q > 18n+4 = %d "+
				"(шум p·r·g + f·m должен укладываться в (−q/2, q/2))",
			q, n, 18*n+4,
		)
	}

	for attempt := 0; attempt < 500; attempt++ {
		// f = 1 + 3F, f ≡ 1 (mod 3)
		F, err := randSmall(n, 1)
		if err != nil {
			return nil, err
		}
		f := make([]int, n)
		for i := range f {
			f[i] = 3 * F[i]
		}
		f[0]++

		// f должен быть обратим в R по модулю q
		fn := normalizePoly(f, q)
		inv, err := InverseModXN(fn, n, q)
		if err != nil {
			continue // неудачный f — пробуем другой
		}

		g, err := randSmall(n, 1)
		if err != nil {
			return nil, err
		}

		h := Mul(g, inv, n, q)
		// h = p·g·f⁻¹ (p = 3): множитель p нужен, чтобы при расшифровании
		// член p·r·g исчезал по модулю p.
		for i := range h {
			h[i] = modQ(3*h[i], q)
		}
		if isZeroPoly(h) {
			continue
		}

		return &KeyPair{
			N: n, Q: q, F: f, H: h,
			Steps: []Step{
				{
					Title: "1. Кольцо многочленов",
					Detail: fmt.Sprintf(
						"Работаем в факторкольце R = Z_%d[x] / (x^%d − 1):\n"+
							"• коэффициенты — вычеты по модулю q = %d;\n"+
							"• при умножении x^n ≡ 1 (циклическая свёртка).\n"+
							"Отдельно используется p = 3: в нём кодируется сообщение и снимается шум при расшифровании.",
						q, n, q,
					),
				},
				{
					Title: "2. Секретный многочлен f",
					Detail: fmt.Sprintf(
						"Строим f = 1 + 3F, где F — малый многочлен с коэффициентами −1, 0, 1:\n"+
							"f(x) = %s\n\n"+
							"Следствия:\n"+
							"• f ≡ 1 (mod 3) — удобно при расшифровании;\n"+
							"• коэффициенты f малы — шум не «заворачивается» по модулю q.\n"+
							"Проверяем, что f обратим в R (расширенный алгоритм Евклида в GF(q)[x]).",
						ToString(f),
					),
				},
				{
					Title: "3. Обратный f⁻¹ mod q",
					Detail: fmt.Sprintf(
						"Найден обратный многочлен:\n"+
							"f⁻¹(x) = %s\n\n"+
							"Проверка: f · f⁻¹ ≡ 1 (mod q, x^n − 1).\n"+
							"Если gcd(f, x^n−1) не константа, f необратим — берём другое f.",
						ToString(inv),
					),
				},
				{
					Title: "4. Открытый ключ h = 3 · g · f⁻¹",
					Detail: fmt.Sprintf(
						"g(x) = %s — случайный малый многочлен (коэффициенты −1, 0, 1).\n"+
							"h(x) = 3 · g · f⁻¹ = %s (mod q).\n\n"+
							"Множитель p = 3 нужен, чтобы при расшифровании член 3·r·g исчез по модулю 3.\n"+
							"Публикуется тройка (n, q, h); f остаётся секретом.",
						ToString(g), ToString(h),
					),
				},
				{
					Title: "5. Проверка параметров",
					Detail: fmt.Sprintf(
						"Условие корректного расшифрования: q > 18n + 4.\n"+
							"Здесь q = %d > 18·%d + 4 = %d.\n"+
							"Тогда |3·r·g + f·m| ≤ 9n+2 = %d < q/2 = %d,\n"+
							"и при центрировании коэффициенты не «заворачиваются» по модулю.",
						q, n, 18*n+4, 9*n+2, q/2,
					),
				},
			},
		}, nil
	}

	return nil, errors.New("не удалось подобрать обратимый f за 500 попыток; смените n или q")
}
