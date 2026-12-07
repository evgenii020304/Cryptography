package ec

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"backend/internal/number"
)

// Attack Attack: bsgs | rho | invalid_curve
func Attack(method string, curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	switch method {
	case "bsgs":
		return attackBSGS(curve, pubX, pubY)
	case "rho":
		return attackRhoEC(curve, pubX, pubY)
	case "invalid_curve":
		return attackInvalidCurve(curve, pubX, pubY)
	default:
		return nil, errors.New("method: bsgs | rho | invalid_curve")
	}
}

type pointKey struct{ x, y string }

func keyOf(P *biPoint) pointKey {
	if P.inf {
		return pointKey{"O", "O"}
	}
	return pointKey{P.x.String(), P.y.String()}
}

func parseAttackInput(curve CurveParams, pubX, pubY string) (*parsedCurve, *biPoint, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, nil, err
	}
	Q, err := parseXY(pubX, pubY)
	if err != nil {
		return nil, nil, fmt.Errorf("Q: %w", err)
	}
	reducePoint(cc.p, Q)
	if !onCurve(cc.p, cc.a, cc.b, Q) {
		return nil, nil, errors.New("Q не лежит на заявленной кривой (сначала invalid_curve / проверка точки)")
	}
	if Q.inf {
		return nil, nil, errors.New("Q = O, логарифм тривиален и не является ключом")
	}
	return cc, Q, nil
}

// Baby-step giant-step: найти d в Q = d·G за O(√n).
func attackBSGS(curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	cc, Q, err := parseAttackInput(curve, pubX, pubY)
	if err != nil {
		return nil, err
	}

	n := cc.n
	m := new(big.Int).Sqrt(n)
	m.Add(m, big.NewInt(1))
	m64 := m.Int64()

	steps := []Step{
		{Title: "Метод", Detail: "Baby-step Giant-step в группе точек: ищем d, Q = d·G."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf(
			"Кривая mod %s, n = %s, G = %s, Q = %s.",
			cc.p.String(), n.String(), fmtPoint(cc.G), fmtPoint(Q),
		)},
		{Title: "Идея", Detail: fmt.Sprintf(
			"Пишем d = i·m + j, m = ⌈√n⌉ = %s. Таблица j·G, затем Q − i·(m·G).",
			m.String(),
		)},
	}

	table := map[pointKey]int64{}
	cur := infPoint()
	for j := int64(0); j < m64; j++ {
		table[keyOf(cur)] = j
		cur, err = addBI(cc.p, cc.a, cur, cc.G)
		if err != nil {
			return nil, err
		}
	}

	mG, err := scalarMulBI(cc.p, cc.a, m, cc.G)
	if err != nil {
		return nil, err
	}
	negMG := negBI(cc.p, mG)
	gamma := clonePoint(Q)

	for i := int64(0); i <= m64; i++ {
		if j, ok := table[keyOf(gamma)]; ok {
			d := new(big.Int).Mul(big.NewInt(i), m)
			d.Add(d, big.NewInt(j))
			d.Mod(d, n)
			chk, err := scalarMulBI(cc.p, cc.a, d, cc.G)
			if err == nil && pointsEqual(chk, Q) {
				steps = append(steps,
					Step{Title: "Совпадение", Detail: fmt.Sprintf("i = %d, j = %d", i, j)},
					Step{Title: "Секрет d", Detail: fmt.Sprintf("d = i·m + j ≡ %s (mod n). Проверка: d·G = Q.", d.String())},
				)
				return &AttackResult{
					Method:  "bsgs",
					Secret:  d.String(),
					Details: "скаляр d восстановлен BSGS на группе точек",
					Steps:   steps,
				}, nil
			}
		}
		gamma, err = addBI(cc.p, cc.a, gamma, negMG)
		if err != nil {
			return nil, err
		}
	}

	return nil, errors.New("BSGS: d не найден")
}

type rhoState struct {
	P    *biPoint
	a, b *big.Int // P = a·G + b·Q
}

func rhoBranch(P *biPoint) int64 {
	if P.inf {
		return 0 // не удваивать O: 2O = O — неподвижная точка
	}
	return new(big.Int).Mod(P.x, big.NewInt(3)).Int64()
}

func rhoStep(s rhoState, p, aEC, n *big.Int, G, Q *biPoint) (rhoState, error) {
	ns := rhoState{
		P: clonePoint(s.P),
		a: new(big.Int).Set(s.a),
		b: new(big.Int).Set(s.b),
	}
	var err error
	switch rhoBranch(ns.P) {
	case 0:
		ns.P, err = addBI(p, aEC, ns.P, G)
		ns.a.Mod(new(big.Int).Add(ns.a, big.NewInt(1)), n)
	case 1:
		ns.P, err = addBI(p, aEC, ns.P, ns.P)
		ns.a.Mod(new(big.Int).Mul(ns.a, big.NewInt(2)), n)
		ns.b.Mod(new(big.Int).Mul(ns.b, big.NewInt(2)), n)
	default:
		ns.P, err = addBI(p, aEC, ns.P, Q)
		ns.b.Mod(new(big.Int).Add(ns.b, big.NewInt(1)), n)
	}
	return ns, err
}

func solveECDLPCongruence(p, aEC, n, aDiff, bDiff *big.Int, G, Q *biPoint) *big.Int {
	if bDiff.Sign() == 0 {
		return nil
	}
	inv, err := number.ModInverse(bDiff, n)
	if err != nil {
		return nil
	}
	d := new(big.Int).Mod(new(big.Int).Mul(aDiff, inv), n)
	chk, err := scalarMulBI(p, aEC, d, G)
	if err != nil || !pointsEqual(chk, Q) {
		return nil
	}
	return d
}

// Pollard's Rho для ECDLP: псевдослучайное блуждание P = aG + bQ.
func attackRhoEC(curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	cc, Q, err := parseAttackInput(curve, pubX, pubY)
	if err != nil {
		return nil, err
	}

	steps := []Step{
		{Title: "Метод", Detail: "Pollard's Rho в группе точек — O(√n) памяти O(1)."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf(
			"n = %s, G = %s, Q = %s.",
			cc.n.String(), fmtPoint(cc.G), fmtPoint(Q),
		)},
		{Title: "Идея", Detail: "Состояние (P, a, b) с P = a·G + b·Q. Ветвление по x(P) mod 3: +G, удвоение, +Q. Коллизия даёт сравнение на d."},
	}

	const maxIter = 5000
	const attempts = 16

	for attempt := 0; attempt < attempts; attempt++ {
		a0, err := rand.Int(rand.Reader, cc.n)
		if err != nil {
			return nil, err
		}
		b0, err := rand.Int(rand.Reader, cc.n)
		if err != nil {
			return nil, err
		}
		aG, err := scalarMulBI(cc.p, cc.a, a0, cc.G)
		if err != nil {
			return nil, err
		}
		bQ, err := scalarMulBI(cc.p, cc.a, b0, Q)
		if err != nil {
			return nil, err
		}
		P0, err := addBI(cc.p, cc.a, aG, bQ)
		if err != nil {
			return nil, err
		}

		tortoise := rhoState{P: P0, a: new(big.Int).Set(a0), b: new(big.Int).Set(b0)}
		hare := rhoState{P: clonePoint(P0), a: new(big.Int).Set(a0), b: new(big.Int).Set(b0)}

		for iter := 0; iter < maxIter; iter++ {
			tortoise, err = rhoStep(tortoise, cc.p, cc.a, cc.n, cc.G, Q)
			if err != nil {
				return nil, err
			}
			hare, err = rhoStep(hare, cc.p, cc.a, cc.n, cc.G, Q)
			if err != nil {
				return nil, err
			}
			hare, err = rhoStep(hare, cc.p, cc.a, cc.n, cc.G, Q)
			if err != nil {
				return nil, err
			}
			if !pointsEqual(tortoise.P, hare.P) {
				continue
			}

			aDiff := new(big.Int).Sub(tortoise.a, hare.a)
			aDiff.Mod(aDiff, cc.n)
			bDiff := new(big.Int).Sub(hare.b, tortoise.b)
			bDiff.Mod(bDiff, cc.n)

			d := solveECDLPCongruence(cc.p, cc.a, cc.n, aDiff, bDiff, cc.G, Q)
			if d == nil {
				continue
			}
			steps = append(steps,
				Step{Title: "Коллизия", Detail: fmt.Sprintf("попытка %d, итерация %d", attempt+1, iter+1)},
				Step{Title: "Секрет d", Detail: fmt.Sprintf("d = %s, проверка d·G = Q.", d.String())},
			)
			return &AttackResult{
				Method:  "rho",
				Secret:  d.String(),
				Details: "скаляр d найден алгоритмом Pollard's Rho на группе точек",
				Steps:   steps,
			}, nil
		}
	}

	return nil, errors.New("Pollard's Rho: не сошлось за отведённое число итераций (попробуйте ещё раз или BSGS)")
}

// Invalid Curve: формулы сложения не используют b, поэтому точка с другой кривой
// (тот же a, другой b) проходит «скалярное умножение» и выдаёт d по модулю малого порядка.
func attackInvalidCurve(curve CurveParams, pubX, pubY string) (*AttackResult, error) {
	if curve.P == "" {
		curve = CurveParams{P: "17", A: "2", B: "2", Gx: "5", Gy: "1", N: "19"}
	}
	p, ok := new(big.Int).SetString(curve.P, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	a, ok := new(big.Int).SetString(curve.A, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	b, ok := new(big.Int).SetString(curve.B, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга b")
	}

	steps := []Step{
		{
			Title: "Суть атаки",
			Detail: "Invalid Curve Attack: λ и координаты суммы зависят только от p, a и точек, не от b. " +
				"Если протокол не проверяет y² = x³ + ax + b, противник подставляет точку с другой кривой " +
				"того же a и малого порядка k. Ответ d·P' раскрывает d mod k; несколько таких k собирают d через CRT.",
		},
		{
			Title:  "Защита",
			Detail: "Проверять уравнение кривой, что точка ≠ O, и что её порядок равен заявленному n (или делит n).",
		},
	}

	disc := discriminant(p, a, b)
	steps = append(steps, Step{
		Title:  "Несингулярность заявленной кривой",
		Detail: fmt.Sprintf("Δ ≡ %s (mod p). Нужно Δ ≠ 0.", disc.String()),
	})

	G, gErr := parseXY(curve.Gx, curve.Gy)
	if gErr == nil {
		reducePoint(p, G)
		steps = append(steps, Step{
			Title:  "Проверка G",
			Detail: fmt.Sprintf("G = %s на кривой: %v", fmtPoint(G), onCurve(p, a, b, G)),
		})
	}

	if pubX != "" && pubY != "" {
		if Q, err := parseXY(pubX, pubY); err == nil {
			reducePoint(p, Q)
			okQ := onCurve(p, a, b, Q)
			steps = append(steps, Step{
				Title:  "Проверка Q",
				Detail: fmt.Sprintf("Q = %s на заявленной кривой: %v", fmtPoint(Q), okQ),
			})
			if !okQ && !Q.inf {
				// b' = y² − x³ − a x
				yp := new(big.Int).Mul(Q.y, Q.y)
				x3 := new(big.Int).Mul(Q.x, Q.x)
				x3.Mul(x3, Q.x)
				ax := new(big.Int).Mul(a, Q.x)
				bp := new(big.Int).Sub(yp, x3)
				bp.Sub(bp, ax)
				bp.Mod(bp, p)
				ord, err := orderOf(p, a, Q, int(p.Int64())+40)
				detail := fmt.Sprintf("Q лежит на кривой с b' = %s (тот же a). ", bp.String())
				if err == nil {
					detail += fmt.Sprintf("Порядок Q на этой кривой k = %d. Оракул d·Q выдал бы d mod %d.", ord, ord)
				}
				steps = append(steps, Step{Title: "Неверная кривая для Q", Detail: detail})
			}
		}
	}

	// Пример сестры: b' = 0, точка T = (0, 0), 2T = O (y = 0).
	bTwin := big.NewInt(0)
	T := &biPoint{x: big.NewInt(0), y: big.NewInt(0)}
	if onCurve(p, a, bTwin, T) {
		ordT, err := orderOf(p, a, T, 16)
		if err == nil {
			steps = append(steps, Step{
				Title: "Пример вредоносной точки",
				Detail: fmt.Sprintf(
					"Кривая E': y² = x³ + %sx (b' = 0). Точка T = %s лежит на E', порядок k = %d. "+
						"Удвоение: 2T = O (касательная вертикальна, y = 0). "+
						"Если устройство посчитает d·T без проверки b, ответ будет O при чётном d и T при нечётном — утечка d mod %d.",
					a.String(), fmtPoint(T), ordT, ordT,
				),
			})
		}
	}

	return &AttackResult{
		Method:  "invalid_curve",
		Details: "проверка точек и демонстрация сестры кривой; полный CRT требует оракул скалярного умножения",
		Steps:   steps,
	}, nil
}
