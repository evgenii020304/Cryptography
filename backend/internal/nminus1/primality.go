package nminus1

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"cryptography/internal/number"
)

// FermatTest проверяет a^{n−1} ≡ 1 (mod n) (малая теорема Ферма).
// Если сравнение не выполняется — n точно составное.
// Если выполняется — n «вероятно простое» (возможны псевдопростые и числа Кармайкла).
func FermatTest(nStr string, aStr string) (*PrimalityN1Result, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}
	if aStr == "" {
		aStr = "2"
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Cmp(big.NewInt(1)) <= 0 {
		return nil, errors.New("некорректное n")
	}
	a, ok := new(big.Int).SetString(aStr, 10)
	if !ok || a.Sign() <= 0 {
		return nil, errors.New("некорректная база a")
	}

	steps := []Step{
		{
			Title: "Малая теорема Ферма",
			Detail: fmt.Sprintf(
				"Если n простое и gcd(a, n) = 1, то a^{n−1} ≡ 1 (mod n). "+
					"Проверяем для a = %s, n = %s.",
				a.String(), n.String(),
			),
		},
	}

	if n.Cmp(big.NewInt(2)) == 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: true, Method: "fermat",
			Details: "n = 2 — простое",
			Steps:   append(steps, Step{Title: "Итог", Detail: "2 — простое число."}),
		}, nil
	}
	if n.Bit(0) == 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: false, Method: "fermat",
			Details: "чётное n > 2 — составное",
			Steps:   append(steps, Step{Title: "Итог", Detail: "Любое чётное n > 2 составное."}),
		}, nil
	}

	g, _, _ := number.ExtendedGCD(a, n)
	if g.Cmp(big.NewInt(1)) != 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: false, Method: "fermat",
			Details: fmt.Sprintf("gcd(a,n) = %s ≠ 1", g.String()),
			Steps: append(steps, Step{
				Title:  "Общий делитель",
				Detail: fmt.Sprintf("gcd(%s, %s) = %s → n составное (нашли делитель).", a.String(), n.String(), g.String()),
			}),
		}, nil
	}

	nMinus1 := new(big.Int).Sub(n, big.NewInt(1))
	res := new(big.Int).Exp(a, nMinus1, n)
	steps = append(steps, Step{
		Title: "Вычисление a^{n−1} mod n",
		Detail: fmt.Sprintf(
			"Быстрое возведение в степень: a^{n−1} ≡ %s (mod n).",
			res.String(),
		),
	})

	if res.Cmp(big.NewInt(1)) != 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: false, Method: "fermat",
			Details: "a^{n−1} ≢ 1 → n составное",
			Steps: append(steps, Step{
				Title:  "Итог",
				Detail: "Сравнение не выполнено → n гарантированно составное.",
			}),
		}, nil
	}

	return &PrimalityN1Result{
		N: n.String(), IsPrime: true, Method: "fermat",
		Details: "a^{n−1} ≡ 1 — вероятно простое (осторожно: псевдопростые, числа Кармайкла)",
		Steps: append(steps, Step{
			Title: "Итог",
			Detail: "Сравнение выполнено. n может быть простым, но тест Ферма не доказывает простоту " +
				"(существуют составные n, проходящие тест для данной a).",
		}),
	}, nil
}

// PocklingtonTest — достаточный признак простоты при известных
// простых делителях n−1.
//
// factorsStr — простые множители n−1 через запятую.
// Например для n−1 = 2^3 · 3:
//
//	"2,2,2,3"
func PocklingtonTest(
	nStr string,
	factorsStr string,
) (*PrimalityN1Result, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}

	if factorsStr == "" {
		return nil, errors.New(
			"нужно передать простые множители n−1",
		)
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Cmp(big.NewInt(2)) < 0 {
		return nil, errors.New("некорректное n")
	}

	nMinusOne := new(big.Int).Sub(
		n,
		big.NewInt(1),
	)

	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Признак Поклингтона для проверки простоты n.",
		},
		{
			Title: "Входные данные",
			Detail: fmt.Sprintf(
				"n = %s, простые множители n−1: %s.",
				n.String(),
				factorsStr,
			),
		},
	}

	var factors []*big.Int
	seen := make(map[string]bool)

	for _, part := range strings.Split(factorsStr, ",") {
		part = strings.TrimSpace(part)

		if part == "" {
			continue
		}

		q, ok := new(big.Int).SetString(part, 10)
		if !ok || q.Cmp(big.NewInt(2)) < 0 {
			return nil, fmt.Errorf(
				"некорректный простой множитель %q",
				part,
			)
		}

		// Проверяем, что q действительно простое.
		if !q.ProbablyPrime(32) {
			return nil, fmt.Errorf(
				"число q = %s не является простым",
				q.String(),
			)
		}

		// Проверяем, что q делит n−1.
		if new(big.Int).Mod(nMinusOne, q).Sign() != 0 {
			return nil, fmt.Errorf(
				"q = %s не делит n−1",
				q.String(),
			)
		}

		// Запрещаем повторять один и тот же q.
		// Если нужна кратность, её нужно указывать
		// отдельным параметром в расширенной версии.
		if seen[q.String()] {
			return nil, fmt.Errorf(
				"простой множитель q = %s указан повторно",
				q.String(),
			)
		}

		seen[q.String()] = true
		factors = append(factors, q)
	}

	if len(factors) == 0 {
		return nil, errors.New(
			"не найдено ни одного простого множителя n−1",
		)
	}

	// Вычисляем F = произведение известных простых множителей.
	F := big.NewInt(1)

	for _, q := range factors {
		F.Mul(F, q)
	}

	steps = append(steps, Step{
		Title: "Вычисление F",
		Detail: fmt.Sprintf(
			"F = произведение известных простых множителей = %s.",
			F.String(),
		),
	})

	// Проверяем условие F > sqrt(n).
	sqrtN := new(big.Int).Sqrt(n)

	if F.Cmp(sqrtN) <= 0 {
		return &PrimalityN1Result{
			N:       n.String(),
			IsPrime: false,
			Method:  "pocklington",
			Details: fmt.Sprintf(
				"Простота не подтверждена: F = %s не больше sqrt(n) = %s.",
				F.String(),
				sqrtN.String(),
			),
			Steps: append(steps, Step{
				Title: "Проверка F > sqrt(n)",
				Detail: fmt.Sprintf(
					"F = %s <= sqrt(n) = %s. "+
						"Нужно указать больше известных простых множителей n−1.",
					F.String(),
					sqrtN.String(),
				),
			}),
		}, nil
	}

	// Ищем базу a, для которой одновременно:
	//   gcd(a, n) = 1,  a^{n−1} ≡ 1 (mod n),
	//   и для каждого простого q | F:  gcd(a^{(n−1)/q} − 1, n) = 1.
	var a *big.Int
	for candidate := int64(2); candidate <= 200; candidate++ {
		cur := big.NewInt(candidate)
		g, _, _ := number.ExtendedGCD(cur, n)
		if g.Cmp(big.NewInt(1)) != 0 {
			continue
		}
		if new(big.Int).Exp(cur, nMinusOne, n).Cmp(big.NewInt(1)) != 0 {
			continue
		}
		ok := true
		for _, q := range factors {
			exp := new(big.Int).Div(new(big.Int).Set(nMinusOne), q)
			val := new(big.Int).Exp(cur, exp, n)
			val.Sub(val, big.NewInt(1))
			hg, _, _ := number.ExtendedGCD(val, n)
			if hg.Cmp(big.NewInt(1)) != 0 {
				ok = false
				break
			}
		}
		if ok {
			a = cur
			break
		}
	}

	if a == nil {
		return &PrimalityN1Result{
			N:       n.String(),
			IsPrime: false,
			Method:  "pocklington",
			Details: "не найдена база a, удовлетворяющая всем условиям Поклингтона (простота не доказана этим набором множителей)",
			Steps: append(steps, Step{
				Title:  "Поиск базы a",
				Detail: "Перебор a = 2…200 не дал свидетеля, для которого a^{n−1}≡1 и gcd(a^{(n−1)/q}−1, n)=1 по всем q. Условия признака не выполнены.",
			}),
		}, nil
	}

	steps = append(steps, Step{
		Title: "Выбор базы a",
		Detail: fmt.Sprintf(
			"Найдена база a = %s: gcd(a,n)=1, a^{n−1} ≡ 1 (mod n), и для каждого q выполняется gcd(a^{(n−1)/q}−1, n)=1.",
			a.String(),
		),
	})

	// Для отчёта повторяем проверки по каждому q.
	for _, q := range factors {
		exponent := new(big.Int).Div(new(big.Int).Set(nMinusOne), q)
		value := new(big.Int).Exp(a, exponent, n)
		value.Sub(value, big.NewInt(1))
		g, _, _ := number.ExtendedGCD(value, n)
		steps = append(steps, Step{
			Title:  fmt.Sprintf("Проверка для q = %s", q.String()),
			Detail: fmt.Sprintf("gcd(a^((n−1)/q) − 1, n) = %s.", g.String()),
		})
	}

	steps = append(steps, Step{
		Title: "Итог",
		Detail: fmt.Sprintf(
			"F = %s > sqrt(n) = %s; все условия Поклингтона выполнены. "+
				"Число n простое.",
			F.String(),
			sqrtN.String(),
		),
	})

	return &PrimalityN1Result{
		N:       n.String(),
		IsPrime: true,
		Method:  "pocklington",
		Details: "все условия признака Поклингтона выполнены — n простое",
		Steps:   steps,
	}, nil
}
