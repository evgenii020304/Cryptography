package mersenne

import (
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

const (
	maxComputeP = 4096
	maxLucasP   = 1024
	// Для небольших p показываем все s_i; иначе только формулу и итог.
	maxRecordedLLIters = 16
)

func mersenneNumber(p int) *big.Int {
	m := new(big.Int).Lsh(big.NewInt(1), uint(p))
	return m.Sub(m, big.NewInt(1))
}

func isPrimeExponent(p int) bool {
	return number.IsProbablyPrime(big.NewInt(int64(p)), 32)
}

func smallestFactor(p int) int {
	if p%2 == 0 {
		return 2
	}
	for d := 3; d <= p/d; d += 2 {
		if p%d == 0 {
			return d
		}
	}
	return p
}

// Compute возвращает число Мерсена M_p = 2^p − 1.
func Compute(p int) (*NumberResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}
	if p > maxComputeP {
		return nil, fmt.Errorf("p слишком велико (максимум %d)", maxComputeP)
	}

	m := mersenneNumber(p)
	steps := []Step{
		{
			Title: "Определение",
			Detail: fmt.Sprintf(
				"Число Мерсена с показателем p: M_p = 2^p − 1. Здесь p = %d.",
				p,
			),
		},
		{
			Title: "Вычисление 2^p",
			Detail: fmt.Sprintf(
				"Сдвигаем бит 1 на %d позиций влево → 2^p, затем вычитаем 1. "+
					"В двоичной записи M_p — это ровно %d единиц.",
				p, p,
			),
		},
	}

	if isPrimeExponent(p) {
		steps = append(steps, Step{
			Title: "Показатель",
			Detail: fmt.Sprintf(
				"p = %d простое, поэтому M_p может быть как простым, так и составным. "+
					"Необходимое условие выполнено; достаточную проверку даёт тест Люка–Лемера.",
				p,
			),
		})
	} else {
		d := smallestFactor(p)
		md := mersenneNumber(d)
		steps = append(steps, Step{
			Title: "Составной показатель",
			Detail: fmt.Sprintf(
				"p = %d составное (делитель d = %d). Если d делит n, то M_d делит M_n: "+
					"2^n − 1 = (2^d − 1)·(2^{n−d} + 2^{n−2d} + … + 1). "+
					"В частности M_%d = %s делит M_%d, поэтому M_%d составное.",
				p, d, d, md.String(), p, p,
			),
		})
	}

	steps = append(steps, Step{
		Title:  "Результат",
		Detail: fmt.Sprintf("M_%d = %s (%d бит).", p, m.String(), m.BitLen()),
	})

	return &NumberResult{
		P:     p,
		Value: m.String(),
		Bits:  m.BitLen(),
		Steps: steps,
	}, nil
}

// LucasLehmer проверяет простоту числа Мерсена.
//
// Теорема (Люка–Лемер). Пусть p — нечётное простое, M = 2^p − 1,
// s_0 = 4, s_{i+1} = s_i² − 2 mod M. Тогда M простое ⇔ s_{p−2} ≡ 0 (mod M).
//
// Для p = 2 отдельно: M_2 = 3 простое.
// Если p составное и p > 1, то M_p всегда составное (тест не применяют).
func LucasLehmer(p int) (*PrimalityResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}
	if p > maxLucasP {
		return nil, fmt.Errorf("p слишком велико для теста (максимум %d)", maxLucasP)
	}

	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Тест Люка–Лемера — детерминированный критерий простоты M_p = 2^p − 1 при простом нечётном p.",
		},
		{
			Title:  "Показатель",
			Detail: fmt.Sprintf("p = %d", p),
		},
	}

	if p == 2 {
		return &PrimalityResult{
			P:       2,
			IsPrime: true,
			Method:  "lucas-lehmer",
			Value:   "3",
			Details: "M_2 = 3 — простое число.",
			Steps: append(steps, Step{
				Title:  "Особый случай",
				Detail: "Для p = 2 получаем M_2 = 2² − 1 = 3. Это единственное чётное простое Мерсена; рекуррента начинается с нечётного p.",
			}),
		}, nil
	}

	m := mersenneNumber(p)

	if p%2 == 0 {
		three := big.NewInt(3)
		cofactor := new(big.Int).Div(m, three)
		steps = append(steps, Step{
			Title: "Чётный показатель",
			Detail: fmt.Sprintf(
				"p > 2 чётное, значит 2 делит p, а тогда M_2 = 3 делит M_p. "+
					"M_%d = 3 · %s — составное. Тест Люка–Лемера не применяют.",
				p, cofactor.String(),
			),
		})
		return &PrimalityResult{
			P:       p,
			IsPrime: false,
			Method:  "lucas-lehmer",
			Value:   m.String(),
			Details: "p чётное и больше 2, поэтому M_p составное (делится на 3).",
			Steps:   steps,
		}, nil
	}

	if !isPrimeExponent(p) {
		d := smallestFactor(p)
		md := mersenneNumber(d)
		cofactor := new(big.Int).Div(m, md)
		steps = append(steps, Step{
			Title: "Составной показатель",
			Detail: fmt.Sprintf(
				"p = %d составное, наименьший делитель d = %d. "+
					"Тест Люка–Лемера требует простого p. "+
					"По тождеству M_d | M_p: M_%d = %s, M_%d = %s · %s.",
				p, d, d, md.String(), p, md.String(), cofactor.String(),
			),
		})
		return &PrimalityResult{
			P:       p,
			IsPrime: false,
			Method:  "lucas-lehmer",
			Value:   m.String(),
			Details: fmt.Sprintf("Показатель p составной → M_p составное (делится на M_%d = %s).", d, md.String()),
			Steps:   steps,
		}, nil
	}

	steps = append(steps, Step{
		Title:  "Число Мерсена",
		Detail: fmt.Sprintf("p простое. M_%d = 2^%d − 1 = %s.", p, p, m.String()),
	})

	s := big.NewInt(4)
	two := big.NewInt(2)
	iters := p - 2
	record := iters <= maxRecordedLLIters

	for i := 0; i < iters; i++ {
		s.Mul(s, s)
		s.Sub(s, two)
		s.Mod(s, m)
		if record {
			steps = append(steps, Step{
				Title:  fmt.Sprintf("s_%d", i+1),
				Detail: fmt.Sprintf("s_%d = s_%d² − 2 mod M = %s.", i+1, i, s.String()),
			})
		}
	}

	if !record {
		steps = append(steps, Step{
			Title: "Рекуррентная последовательность",
			Detail: fmt.Sprintf(
				"s_0 = 4; выполнено %d итераций s ← s² − 2 mod M. Промежуточные значения не выводятся (слишком длинная цепочка).",
				iters,
			),
		})
	}

	isPrime := s.Sign() == 0
	var verdict string
	if isPrime {
		verdict = fmt.Sprintf("s_{p−2} ≡ 0 (mod M_%d) → M_%d простое.", p, p)
	} else {
		verdict = fmt.Sprintf("s_{p−2} = %s ≢ 0 (mod M_%d) → M_%d составное.", s.String(), p, p)
	}

	steps = append(steps,
		Step{
			Title:  "Итоговое значение",
			Detail: fmt.Sprintf("s_{%d} = %s.", p-2, s.String()),
		},
		Step{
			Title:  "Критерий Люка–Лемера",
			Detail: verdict,
		},
	)

	return &PrimalityResult{
		P:       p,
		IsPrime: isPrime,
		Method:  "lucas-lehmer",
		Value:   m.String(),
		Details: verdict,
		Steps:   steps,
	}, nil
}

// KnownExponents возвращает известные показатели простых чисел Мерсена (учебный фрагмент списка).
func KnownExponents() (*ListResult, error) {
	exponents := []int{
		2, 3, 5, 7, 13, 17, 19, 31, 61, 89, 107, 127,
		521, 607, 1279, 2203, 2281, 3217, 4253, 4423,
		9689, 9941, 11213, 19937, 21701, 23209, 44497,
	}

	return &ListResult{
		Exponents: exponents,
		Note:      "Неполный список показателей p, для которых M_p — простое Мерсена. Актуальные находки публикует GIMPS.",
		Steps: []Step{
			{
				Title:  "Связь p и M_p",
				Detail: "Если M_p = 2^p − 1 простое, то p обязано быть простым. Обратное неверно: p = 11 простое, но M_11 = 2047 = 23·89.",
			},
			{
				Title:  "Как проверяют",
				Detail: "Для простого нечётного p применяют тест Люка–Лемера: s_0 = 4, s_{i+1} = s_i² − 2 mod M_p, простота ⇔ s_{p−2} ≡ 0.",
			},
			{
				Title:  "Список в ответе",
				Detail: fmt.Sprintf("Приведено %d классических показателей (от 2 до 44497) для демонстрации в портфолио.", len(exponents)),
			},
		},
	}, nil
}
