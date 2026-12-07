package nplus1

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"backend/internal/number"
)

// LucasTest — достаточный признак простоты, опирающийся на разложение n+1
// и последовательности Люка.
//
// factorsStr — простые делители n+1 через запятую (без повторов).
// Пример: для n = 31, n+1 = 32 = 2^5 → "2"
//
// Условия (классический вариант):
//
//	существует P, Q такие, что
//	• gcd(n, 2QD) = 1, D = P²−4Q, (D/n) = −1
//	• U_{n+1} ≡ 0 (mod n)
//	• для каждого простого q | (n+1):  gcd(U_{(n+1)/q}, n) = 1
//
// Тогда n простое (при достаточно большом произведении известных множителей).
func LucasTest(nStr, factorsStr string) (*LucasResult, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}
	if factorsStr == "" {
		return nil, errors.New("нужно передать простые делители n+1")
	}

	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Cmp(big.NewInt(2)) <= 0 {
		return nil, errors.New("некорректное n")
	}
	if n.Bit(0) == 0 {
		return &LucasResult{
			N: n.String(), IsPrime: false, Method: "lucas_nplus1",
			Details: "чётное n > 2 — составное",
			Steps:   []Step{{Title: "Итог", Detail: "Чётное n > 2 всегда составное."}},
		}, nil
	}

	nPlus1 := new(big.Int).Add(n, big.NewInt(1))

	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Признак простоты на основе последовательностей Люка и разложения n+1.",
		},
		{
			Title:  "Входные данные",
			Detail: fmt.Sprintf("n = %s, простые делители n+1: %s.", n.String(), factorsStr),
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
			return nil, fmt.Errorf("некорректный множитель %q", part)
		}
		if !q.ProbablyPrime(32) {
			return nil, fmt.Errorf("q = %s не является простым", q.String())
		}
		if new(big.Int).Mod(nPlus1, q).Sign() != 0 {
			return nil, fmt.Errorf("q = %s не делит n+1", q.String())
		}
		if seen[q.String()] {
			return nil, fmt.Errorf("множитель %s указан повторно", q.String())
		}
		seen[q.String()] = true
		factors = append(factors, q)
	}

	if len(factors) == 0 {
		return nil, errors.New("не указано ни одного простого делителя n+1")
	}

	F := big.NewInt(1)
	for _, q := range factors {
		F.Mul(F, q)
	}

	sqrtN := new(big.Int).Sqrt(n)
	steps = append(steps, Step{
		Title:  "Произведение известных множителей",
		Detail: fmt.Sprintf("F = %s, √n ≈ %s.", F.String(), sqrtN.String()),
	})

	if F.Cmp(sqrtN) <= 0 {
		return &LucasResult{
			N: n.String(), IsPrime: false, Method: "lucas_nplus1",
			Details: "F не превышает √n — условий недостаточно для доказательства простоты",
			Steps: append(steps, Step{
				Title:  "Проверка F > √n",
				Detail: "Нужно указать больше известных простых делителей n+1.",
			}),
		}, nil
	}

	// Ищем подходящие P, Q
	var foundP, foundQ *big.Int
	one := big.NewInt(1)

	for pCand := int64(1); pCand <= 20 && foundP == nil; pCand++ {
		for qCand := int64(-10); qCand <= 10 && foundP == nil; qCand++ {
			if qCand == 0 {
				continue
			}
			P := big.NewInt(pCand)
			Q := big.NewInt(qCand)

			D := new(big.Int).Mul(P, P)
			D.Sub(D, new(big.Int).Lsh(Q, 2)) // P² − 4Q

			// gcd(n, 2QD) == 1
			g2q, _, _ := number.ExtendedGCD(new(big.Int).Lsh(Q, 1), n)
			gD, _, _ := number.ExtendedGCD(D, n)
			if g2q.Cmp(one) != 0 || gD.Cmp(one) != 0 {
				continue
			}

			// Символ Якоби (D/n) должен быть −1
			jac := big.Jacobi(D, n)
			if jac != -1 {
				continue
			}

			// Основное условие: U_{n+1} ≡ 0 (mod n)
			U, _ := lucasUV(nPlus1, P, Q, n)
			if U.Sign() != 0 {
				continue
			}

			// Условия по каждому q
			okAll := true
			for _, q := range factors {
				exp := new(big.Int).Div(nPlus1, q)
				Uq, _ := lucasUV(exp, P, Q, n)
				g, _, _ := number.ExtendedGCD(Uq, n)
				if g.Cmp(one) != 0 {
					okAll = false
					break
				}
			}
			if okAll {
				foundP, foundQ = P, Q
				break
			}
		}
	}

	if foundP == nil {
		return &LucasResult{
			N: n.String(), IsPrime: false, Method: "lucas_nplus1",
			Details: "не найдены параметры P, Q, удовлетворяющие всем условиям Люка",
			Steps: append(steps, Step{
				Title:  "Поиск параметров",
				Detail: "Перебор небольших P, Q не дал свидетеля. Простота этим набором множителей не доказана.",
			}),
		}, nil
	}

	steps = append(steps, Step{
		Title:  "Параметры последовательности",
		Detail: fmt.Sprintf("Найдены P = %s, Q = %s. Выполнены условия на символ Якоби и U_{n+1} ≡ 0.", foundP.String(), foundQ.String()),
	})

	// Для отчёта повторяем проверки
	for _, q := range factors {
		exp := new(big.Int).Div(nPlus1, q)
		Uq, _ := lucasUV(exp, foundP, foundQ, n)
		g, _, _ := number.ExtendedGCD(Uq, n)
		steps = append(steps, Step{
			Title:  fmt.Sprintf("Проверка для q = %s", q.String()),
			Detail: fmt.Sprintf("gcd(U_{(n+1)/q}, n) = %s.", g.String()),
		})
	}

	steps = append(steps, Step{
		Title:  "Итог",
		Detail: fmt.Sprintf("Все условия выполнены. F = %s > √n. Число n простое.", F.String()),
	})

	return &LucasResult{
		N:       n.String(),
		IsPrime: true,
		Method:  "lucas_nplus1",
		P:       foundP.String(),
		Q:       foundQ.String(),
		Details: "все условия признака Люка (n+1) выполнены — n простое",
		Steps:   steps,
	}, nil
}
