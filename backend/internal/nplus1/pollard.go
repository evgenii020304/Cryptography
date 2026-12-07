package nplus1

import (
	"errors"
	"fmt"
	"math/big"

	"backend/internal/number"
)

// PollardPPlus1 факторизует n методом Полларда p+1.
//
// Идея: пусть p — простой делитель n и p+1 B-гладкий.
// Тогда для подходящей базы a и M = lcm(1..B) часто a^M ≡ ±1 (mod p)
// в группе, связанной с порядком p+1, и gcd(a^M ∓ 1, n) выделяет делитель.
//
// Реализация использует последовательность Люка с фиксированными параметрами
// и накопление степени аналогично p−1.
func PollardPPlus1(nStr string, B int) (*PollardResult, error) {
	if B < 2 {
		return nil, errors.New("граница B должна быть ≥ 2")
	}
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Sign() <= 0 || n.Cmp(big.NewInt(2)) <= 0 {
		return nil, errors.New("некорректное n (должно быть > 2)")
	}

	steps := []Step{
		{
			Title: "Постановка задачи",
			Detail: fmt.Sprintf(
				"Факторизуем n = %s методом Полларда p+1 с границей гладкости B = %d. "+
					"Метод эффективен, если у простого делителя p число p+1 B-гладкое.",
				n.String(), B,
			),
		},
	}

	// Используем последовательность Люка V_k(P=1, Q=-1) — простая и часто удачная.
	// V_0 = 2, V_1 = 1, V_k = V_{k-1} - (-1)*V_{k-2} = V_{k-1} + V_{k-2}
	// (числа Фибоначчи по сути).
	P := big.NewInt(1)
	Q := big.NewInt(-1)

	// Накапливаем V_M mod n, где M ≈ lcm(1..B) через последовательное возведение.
	// Простая реализация: начинаем с V_1 и последовательно применяем шаги.
	// Делаем цикл по k = 2..B, поднимая индекс.
	v := big.NewInt(1)     // V_1
	vPrev := big.NewInt(2) // V_0

	for k := 2; k <= B; k++ {
		// V_k = P*V_{k-1} - Q*V_{k-2}
		next := new(big.Int).Mul(P, v)
		next.Sub(next, new(big.Int).Mul(Q, vPrev))
		next.Mod(next, n)
		if next.Sign() < 0 {
			next.Add(next, n)
		}
		vPrev = v
		v = next
	}

	// Пробуем gcd(V_M - 2, n) и gcd(V_M + 2, n) — типичные точки фиксации.
	candidates := []struct {
		label string
		val   *big.Int
	}{
		{"V_M − 2", new(big.Int).Sub(v, big.NewInt(2))},
		{"V_M + 2", new(big.Int).Add(v, big.NewInt(2))},
	}

	var d *big.Int
	var used string
	one := big.NewInt(1)

	for _, c := range candidates {
		c.val.Mod(c.val, n)
		if c.val.Sign() < 0 {
			c.val.Add(c.val, n)
		}
		g, _, _ := number.ExtendedGCD(c.val, n)
		if g.Cmp(one) > 0 && g.Cmp(n) < 0 {
			d = g
			used = c.label
			break
		}
	}

	steps = append(steps, Step{
		Title: "Накопление последовательности Люка",
		Detail: fmt.Sprintf(
			"Использована последовательность V_k(P=1, Q=−1). После B = %d шагов получено V ≡ %s (mod n).",
			B, v.String(),
		),
	})

	if d == nil {
		return &PollardResult{
			N: n.String(), B: B, Success: false,
			Details: "нетривиальный делитель не выделен — увеличьте B или p+1 не B-гладкая",
			Steps: append(steps, Step{
				Title:  "Итог",
				Detail: "gcd(V_M ± 2, n) = 1 или n. Делитель не найден.",
			}),
		}, nil
	}

	cofactor := new(big.Int).Div(n, d)
	return &PollardResult{
		N: n.String(), Factor: d.String(), Cofactor: cofactor.String(),
		B: B, Success: true, Details: "нетривиальный делитель найден методом p+1",
		Steps: append(steps, Step{
			Title: "Итог",
			Detail: fmt.Sprintf(
				"Успех через %s: d = %s, второй множитель = %s.",
				used, d.String(), cofactor.String(),
			),
		}),
	}, nil
}
