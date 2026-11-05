package nminus1

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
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

	g := new(big.Int).GCD(nil, nil, a, n)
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

// PocklingtonTest — достаточный признак простоты при известных простых делителях n−1.
//
// Упрощённая схема: пусть F — произведение переданных простых q | (n−1).
// Если a^{n−1} ≡ 1 (mod n) и для каждого q: gcd(a^{(n−1)/q} − 1, n) = 1,
// а также F > √n, то n простое.
func PocklingtonTest(nStr string, factorsStr string) (*PrimalityN1Result, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Cmp(big.NewInt(2)) < 0 {
		return nil, errors.New("некорректное n")
	}

	steps := []Step{
		{
			Title: "Признак Поклингтона",
			Detail: "Достаточный критерий простоты n, если известно «достаточно большое» разложение n−1 " +
				"на простые множители и найдена подходящая база a.",
		},
		{Title: "Вход", Detail: fmt.Sprintf("n = %s, множители F: %s", n.String(), factorsStr)},
	}

	var qs []*big.Int
	for _, part := range strings.Split(factorsStr, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		q, ok := new(big.Int).SetString(part, 10)
		if !ok || q.Cmp(big.NewInt(1)) <= 0 {
			return nil, fmt.Errorf("некорректный множитель %q", part)
		}
		qs = append(qs, q)
	}
	if len(qs) == 0 {
		return nil, errors.New("укажите простые делители n−1 через запятую")
	}

	nMinus1 := new(big.Int).Sub(n, big.NewInt(1))
	F := big.NewInt(1)
	for _, q := range qs {
		if new(big.Int).Mod(nMinus1, q).Sign() != 0 {
			return &PrimalityN1Result{
				N: n.String(), IsPrime: false, Method: "pocklington",
				Details: fmt.Sprintf("q = %s не делит n−1", q.String()),
				Steps: append(steps, Step{
					Title:  "Проверка q | (n−1)",
					Detail: fmt.Sprintf("%s не делит n−1 = %s — список множителей неверен.", q.String(), nMinus1.String()),
				}),
			}, nil
		}
		F.Mul(F, q)
	}
	steps = append(steps, Step{
		Title: "Произведение F",
		Detail: fmt.Sprintf(
			"F = ∏ q_i = %s (упрощённо без учёта кратностей). n−1 = %s.",
			F.String(), nMinus1.String(),
		),
	})

	a := big.NewInt(2)
	if new(big.Int).GCD(nil, nil, a, n).Cmp(big.NewInt(1)) != 0 {
		a = big.NewInt(3)
	}

	an1 := new(big.Int).Exp(a, nMinus1, n)
	if an1.Cmp(big.NewInt(1)) != 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: false, Method: "pocklington",
			Details: "a^{n−1} ≢ 1 (mod n)",
			Steps: append(steps, Step{
				Title:  "Условие a^{n−1} ≡ 1",
				Detail: fmt.Sprintf("Для a = %s получили %s ≠ 1 → условие не выполнено.", a.String(), an1.String()),
			}),
		}, nil
	}
	steps = append(steps, Step{
		Title:  "Условие a^{n−1} ≡ 1",
		Detail: fmt.Sprintf("База a = %s: a^{n−1} ≡ 1 (mod n) — выполнено.", a.String()),
	})

	for _, q := range qs {
		exp := new(big.Int).Div(nMinus1, q)
		t := new(big.Int).Exp(a, exp, n)
		t.Sub(t, big.NewInt(1))
		g := new(big.Int).GCD(nil, nil, t, n)
		steps = append(steps, Step{
			Title: fmt.Sprintf("Условие для простого q = %s", q.String()),
			Detail: fmt.Sprintf(
				"Считаем gcd(a^{(n−1)/q} − 1, n) = %s. Нужно, чтобы НОД был равен 1 "+
					"(иначе порядок a в группе не «задевает» множитель q должным образом).",
				g.String(),
			),
		})
		if g.Cmp(big.NewInt(1)) != 0 {
			return &PrimalityN1Result{
				N: n.String(), IsPrime: false, Method: "pocklington",
				Details: fmt.Sprintf("условие для q=%s не выполнено", q.String()),
				Steps: append(steps, Step{
					Title:  "Итог",
					Detail: "Признак Поклингтона не подтвердил простоту при данной базе/множителях.",
				}),
			}, nil
		}
	}

	sqrtN := new(big.Int).Sqrt(n)
	if F.Cmp(sqrtN) <= 0 {
		return &PrimalityN1Result{
			N: n.String(), IsPrime: false, Method: "pocklington",
			Details: fmt.Sprintf("F = %s ≤ √n = %s", F.String(), sqrtN.String()),
			Steps: append(steps, Step{
				Title: "Сравнение F и √n",
				Detail: fmt.Sprintf(
					"Условия по a выполнены, но F = %s не больше √n = %s. "+
						"Для достаточного признака нужно более полное разложение n−1.",
					F.String(), sqrtN.String(),
				),
			}),
		}, nil
	}

	return &PrimalityN1Result{
		N: n.String(), IsPrime: true, Method: "pocklington",
		Details: "условия Поклингтона выполнены → n простое",
		Steps: append(steps, Step{
			Title: "Итог",
			Detail: fmt.Sprintf(
				"F = %s > √n = %s, все проверки для a и каждого q успешны → n простое.",
				F.String(), sqrtN.String(),
			),
		}),
	}, nil
}
