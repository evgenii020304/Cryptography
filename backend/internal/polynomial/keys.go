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

// Generate создаёт параметры учебной схемы в кольце
//
//	R = Z_q[x] / (x^n − 1).
//
// Секрет: многочлен f с малыми коэффициентами.
// Открытый ключ h в полной NTRU-схеме равен g·f⁻¹; здесь для простоты h ≈ g
// (демонстрация арифметики кольца и идеи «шум + сообщение»).
func Generate(n, q int) (*KeyPair, error) {
	if n < 2 || q < 3 {
		return nil, errors.New("n ≥ 2, q ≥ 3")
	}

	f, err := randSmall(n, 1)
	if err != nil {
		return nil, err
	}
	if f[0] == 0 {
		f[0] = 1
	}
	g, err := randSmall(n, 1)
	if err != nil {
		return nil, err
	}

	h := make([]int, n)
	for i := 0; i < n; i++ {
		h[i] = modQ(g[i], q)
	}

	return &KeyPair{
		N: n, Q: q, F: f, H: h,
		Steps: []Step{
			{
				Title: "Кольцо многочленов",
				Detail: fmt.Sprintf(
					"Работаем в R = Z_%d[x] / (x^%d − 1): многочлены степени < %d, коэффициенты по модулю %d, "+
						"а при умножении x^n ≡ 1 (циклическая свёртка).",
					q, n, n, q,
				),
			},
			{
				Title: "Секретный многочлен f",
				Detail: fmt.Sprintf(
					"f с малыми коэффициентами (−1, 0, 1): f(x) = %s. В полной схеме f должен быть обратим в R.",
					ToString(f),
				),
			},
			{
				Title: "Вспомогательный g и открытый h",
				Detail: fmt.Sprintf(
					"g(x) = %s. Открытый h в учебной модели берём как g (mod q): h(x) = %s. "+
						"В NTRU было бы h = g · f⁻¹ mod q.",
					ToString(g), ToString(h),
				),
			},
		},
	}, nil
}
