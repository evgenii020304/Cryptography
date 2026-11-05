package mersenne

import (
	"errors"
	"fmt"
	"math/big"
)

// Compute возвращает число Мерсена M_p = 2^p − 1.
// Если p составное, M_p тоже составное; простые Мерсена бывают только при простом p.
func Compute(p int) (*NumberResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}

	// 2^p как сдвиг единицы на p бит влево, затем −1
	m := new(big.Int).Lsh(big.NewInt(1), uint(p))
	m.Sub(m, big.NewInt(1))

	return &NumberResult{
		P:     p,
		Value: m.String(),
		Bits:  m.BitLen(),
		Steps: []Step{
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
						"Все биты результата равны 1 (двоичная запись из p единиц).",
					p,
				),
			},
			{
				Title: "Результат",
				Detail: fmt.Sprintf(
					"M_%d = %s (%d бит). Для проверки простоты при простом p используют тест Люка–Лемера.",
					p, m.String(), m.BitLen(),
				),
			},
		},
	}, nil
}

// LucasLehmer проверяет простоту M_p тестом Люка–Лемера.
//
// Для нечётного p: s_0 = 4, s_{i+1} = s_i² − 2 (mod M_p), i = 0..p−3.
// M_p простое ⇔ s_{p−2} ≡ 0 (mod M_p).
// (Неявно предполагается, что p само простое; иначе M_p заведомо составное.)
func LucasLehmer(p int) (*PrimalityResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}

	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Тест Люка–Лемера — детерминированный критерий простоты чисел Мерсена M_p = 2^p − 1.",
		},
		{
			Title:  "Показатель",
			Detail: fmt.Sprintf("p = %d", p),
		},
	}

	if p == 2 {
		return &PrimalityResult{
			P: 2, IsPrime: true, Method: "lucas-lehmer", Value: "3",
			Details: "M_2 = 3 — простое",
			Steps: append(steps, Step{
				Title:  "Особый случай p = 2",
				Detail: "M_2 = 3 — единственное чётное простое среди кандидатов Мерсена; тест тривиален.",
			}),
		}, nil
	}

	if p%2 == 0 {
		return &PrimalityResult{
			P: p, IsPrime: false, Method: "lucas-lehmer",
			Details: "чётное p > 2 → M_p составное",
			Steps: append(steps, Step{
				Title:  "Чётный показатель",
				Detail: "Если p > 2 чётно, то 2^p − 1 делится на 2^2 − 1 = 3, значит M_p составное.",
			}),
		}, nil
	}

	m := new(big.Int).Lsh(big.NewInt(1), uint(p))
	m.Sub(m, big.NewInt(1))
	steps = append(steps, Step{
		Title:  "Число Мерсена",
		Detail: fmt.Sprintf("M = 2^%d − 1 = %s", p, m.String()),
	})

	// рекуррента s_{i+1} = s_i² − 2 mod M, всего p−2 итерации
	s := big.NewInt(4)
	two := big.NewInt(2)
	for i := 0; i < p-2; i++ {
		s.Mul(s, s)
		s.Sub(s, two)
		s.Mod(s, m)
	}

	isPrime := s.Sign() == 0
	var verdict string
	if isPrime {
		verdict = "s_{p−2} ≡ 0 (mod M) → M_p ПРОСТОЕ (при условии, что p простое)."
	} else {
		verdict = fmt.Sprintf(
			"s_{p−2} = %s ≢ 0 (mod M) → M_p СОСТАВНОЕ (или p не является простым).",
			s.String(),
		)
	}

	steps = append(steps,
		Step{
			Title: "Рекуррентная последовательность",
			Detail: fmt.Sprintf(
				"s_0 = 4; для i = 0..%d: s ← (s² − 2) mod M. После %d шагов получаем s_{p−2}.",
				p-3, p-2,
			),
		},
		Step{
			Title:  "Значение s_{p−2}",
			Detail: fmt.Sprintf("s_{p−2} = %s", s.String()),
		},
		Step{
			Title:  "Критерий и вывод",
			Detail: verdict,
		},
	)

	return &PrimalityResult{
		P: p, IsPrime: isPrime, Method: "lucas-lehmer",
		Value: m.String(), Details: verdict, Steps: steps,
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
				Detail: "Если M_p = 2^p − 1 простое, то показатель p обязан быть простым. Обратное неверно (пример: p = 11, M_11 = 2047 = 23·89).",
			},
			{
				Title:  "Как проверяют",
				Detail: "Для конкретного простого p применяют тест Люка–Лемера (см. вкладку «Люка–Лемер»).",
			},
			{
				Title:  "Список в ответе",
				Detail: fmt.Sprintf("Приведено %d классических показателей (от 2 до 44497) для демонстрации в портфолио.", len(exponents)),
			},
		},
	}, nil
}
