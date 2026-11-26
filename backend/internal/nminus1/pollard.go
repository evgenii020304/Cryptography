package nminus1

import (
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// PollardPMinus1 факторизует n методом Полларда p−1.
//
// Идея: пусть p — простой делитель n и p−1 B-гладкий (все простые множители ≤ B).
// Тогда для a = 2 и M = lcm(1,2,…,B) часто a^M ≡ 1 (mod p), значит
// d = gcd(a^M − 1, n) делится на p. Если 1 < d < n — найден нетривиальный делитель.
//
// Реализация: вместо явного lcm последовательно делаем a ← a^k mod n для k = 2..B.
func PollardPMinus1(nStr string, B int) (*PollardResult, error) {
	if B < 2 {
		return nil, errors.New("граница B должна быть ≥ 2")
	}
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Sign() <= 0 {
		return nil, errors.New("некорректное n")
	}
	if n.Cmp(big.NewInt(2)) <= 0 {
		return nil, errors.New("n должно быть > 2")
	}

	steps := []Step{
		{
			Title: "Постановка задачи",
			Detail: fmt.Sprintf(
				"Факторизуем n = %s методом Полларда p−1 с границей гладкости B = %d. "+
					"Метод эффективен, если у какого-то простого делителя p числа n разность p−1 «гладкая» (множители ≤ B).",
				n.String(), B,
			),
		},
		{
			Title: "Накопление степени",
			Detail: fmt.Sprintf(
				"Стартуем с a = 2. Для k = 2, 3, …, %d выполняем a ← a^k mod n. "+
					"Это имитирует a^{lcm(1..B)} mod n без явного вычисления lcm.",
				B,
			),
		},
	}

	a := big.NewInt(2)
	for k := 2; k <= B; k++ {
		a.Exp(a, big.NewInt(int64(k)), n)
	}

	am1 := new(big.Int).Sub(a, big.NewInt(1))
	d, _, _ := number.ExtendedGCD(am1, n)

	steps = append(steps,
		Step{
			Title:  "Результат возведения",
			Detail: fmt.Sprintf("После цикла a ≡ %s (mod n).", a.String()),
		},
		Step{
			Title: "Вычисление d = gcd(a − 1, n)",
			Detail: fmt.Sprintf(
				"d = gcd(%s − 1, n) = %s. Если p | n и a ≡ 1 (mod p), то p делит a−1, значит p делит d.",
				a.String(), d.String(),
			),
		},
	)

	one := big.NewInt(1)
	if d.Cmp(one) == 0 {
		return &PollardResult{
			N: n.String(), B: B, Success: false,
			Details: "d = 1 — увеличьте B или у делителей n разность p−1 не B-гладкая",
			Steps: append(steps, Step{
				Title:  "Итог",
				Detail: "d = 1: нетривиальный делитель не выделен. Попробуйте большее B.",
			}),
		}, nil
	}
	if d.Cmp(n) == 0 {
		return &PollardResult{
			N: n.String(), B: B, Success: false,
			Details: "d = n — все простые делители «попали» в gcd сразу; смените B",
			Steps: append(steps, Step{
				Title:  "Итог",
				Detail: "d = n: gcd совпал с n, разделить множители не удалось. Другое B иногда помогает.",
			}),
		}, nil
	}

	cofactor := new(big.Int).Div(n, d)
	return &PollardResult{
		N: n.String(), Factor: d.String(), Cofactor: cofactor.String(),
		B: B, Success: true, Details: "нетривиальный делитель найден",
		Steps: append(steps, Step{
			Title: "Итог",
			Detail: fmt.Sprintf(
				"Успех: d = %s — делитель n, второй множитель n/d = %s. Проверьте, что оба > 1.",
				d.String(), cofactor.String(),
			),
		}),
	}, nil
}
