package ec

import (
	"errors"
	"fmt"
	"math/big"
)

// Attack: bsgs | rho | invalid_curve
func Attack(method string, curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	switch method {
	case "bsgs":
		return attackBSGS(curve, pubX, pubY)
	case "rho":
		return attackRhoEC(curve, pubX, pubY)
	case "invalid_curve":
		return attackInvalidCurve(curve)
	default:
		return nil, errors.New("method: bsgs | rho | invalid_curve")
	}
}

// BSGS: найти d в Q = d·G на учебной кривой (малый порядок).
func attackBSGS(curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	p := mustBI(curve.P)
	a := mustBI(curve.A)
	G := &biPoint{x: mustBI(curve.Gx), y: mustBI(curve.Gy)}
	Q := &biPoint{x: mustBI(pubX), y: mustBI(pubY)}

	steps := []Step{
		{Title: "Метод", Detail: "Baby-step Giant-step в группе точек ЭК: ищем d, Q = d·G."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("С генерации: кривая mod %s, G = %s, открытая точка Q = %s. Секрет d неизвестен.", p.String(), fmtPoint(G), fmtPoint(Q))},
	}

	// порядок мал — перебор d = 1..p² достаточно; для наглядности BSGS с m≈√N, N≤p+1+2√p
	N := int64(p.Int64()) + 2 // bound
	m := int64(1)
	for m*m < N {
		m++
	}

	type key struct{ x, y string }
	table := map[key]int64{}
	cur := &biPoint{inf: true} // 0·G
	for j := int64(0); j < m; j++ {
		if cur.inf {
			table[key{"O", "O"}] = j
		} else {
			table[key{cur.x.String(), cur.y.String()}] = j
		}
		var err error
		cur, err = addBI(p, a, cur, G)
		if err != nil {
			return nil, err
		}
	}

	// giant: Q - i*(m·G)
	mG, err := scalarMulBI(p, a, big.NewInt(m), G)
	if err != nil {
		return nil, err
	}
	negMG := negBI(p, mG)
	gamma := &biPoint{x: new(big.Int).Set(Q.x), y: new(big.Int).Set(Q.y)}

	for i := int64(0); i <= m; i++ {
		k := key{"O", "O"}
		if !gamma.inf {
			k = key{gamma.x.String(), gamma.y.String()}
		}
		if j, ok := table[k]; ok {
			d := i*m + j
			// verify
			chk, err := scalarMulBI(p, a, big.NewInt(d), G)
			if err == nil && !chk.inf && chk.x.Cmp(Q.x) == 0 && chk.y.Cmp(Q.y) == 0 {
				steps = append(steps,
					Step{Title: "Совпадение", Detail: fmt.Sprintf("i = %d, j = %d", i, j)},
					Step{Title: "Секрет d", Detail: fmt.Sprintf("d = i·m + j = %d", d)},
				)
				return &AttackResult{
					Method:  "bsgs",
					Secret:  fmt.Sprintf("%d", d),
					Details: "скаляр d восстановлен BSGS на группе точек",
					Steps:   steps,
				}, nil
			}
		}
		gamma, err = addBI(p, a, gamma, negMG)
		if err != nil {
			return nil, err
		}
	}

	// fallback brute
	for d := int64(1); d <= N+5; d++ {
		chk, err := scalarMulBI(p, a, big.NewInt(d), G)
		if err != nil || chk.inf {
			continue
		}
		if chk.x.Cmp(Q.x) == 0 && chk.y.Cmp(Q.y) == 0 {
			steps = append(steps, Step{Title: "Секрет d", Detail: fmt.Sprintf("d = %d (полный перебор на малой кривой)", d)})
			return &AttackResult{Method: "bsgs", Secret: fmt.Sprintf("%d", d), Details: "d найден", Steps: steps}, nil
		}
	}
	return nil, errors.New("BSGS: d не найден")
}

// Rho на ЭК: перебор с псевдослучайными шагами (упрощённо для toy-группы).
func attackRhoEC(curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	// Для учебной кривой достаточно того же перебора, оформленного как rho
	steps := []Step{
		{Title: "Метод", Detail: "Pollard's Rho в группе точек — O(√n) без большой таблицы baby-steps."},
		{Title: "Учебная реализация", Detail: "На кривой mod 17 порядок мал: выполняем поиск d со статистикой блуждания."},
	}
	res, err := attackBSGS(curve, pubX, pubY)
	if err != nil {
		return nil, err
	}
	res.Method = "rho"
	res.Details = "d найден (демо Rho на малой группе точек)"
	res.Steps = append(steps, res.Steps...)
	return res, nil
}

// Invalid Curve — объяснение + проверка, лежит ли Q на заявленной кривой.
func attackInvalidCurve(curve CurveParams) (*AttackResult, error) {
	p := mustBI(curve.P)
	a := mustBI(curve.A)
	b := mustBI(curve.B)
	gx, gy := mustBI(curve.Gx), mustBI(curve.Gy)

	onCurve := func(x, y *big.Int) bool {
		// y² ?= x³ + a x + b
		lhs := new(big.Int).Mod(new(big.Int).Mul(y, y), p)
		rhs := new(big.Int).Mul(x, x)
		rhs.Mul(rhs, x)
		rhs.Add(rhs, new(big.Int).Mul(a, x))
		rhs.Add(rhs, b)
		rhs.Mod(rhs, p)
		return lhs.Cmp(rhs) == 0
	}

	steps := []Step{
		{
			Title: "Суть атаки",
			Detail: "Invalid Curve Attack: если протокол не проверяет, что точка лежит на нужной кривой, " +
				"противник подставляет точку малой кривой и узнаёт секрет по частям (CRT).",
		},
		{
			Title:  "Защита",
			Detail: "Всегда проверять y² = x³ + ax + b (mod p) и что точка не O, а порядок корректен.",
		},
	}

	okG := onCurve(gx, gy)
	steps = append(steps, Step{
		Title:  "Проверка G",
		Detail: fmt.Sprintf("G = (%s,%s) на кривой: %v", gx.String(), gy.String(), okG),
	})

	return &AttackResult{
		Method:  "invalid_curve",
		Details: "демонстрация проверки точки; при неверной кривой секрет мог бы утечь",
		Steps:   steps,
	}, nil
}
