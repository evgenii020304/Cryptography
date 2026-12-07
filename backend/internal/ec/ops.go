package ec

import (
	"errors"
	"fmt"
	"math/big"
)

// PointAddWithSteps складывает две точки и возвращает подробные шаги.
func PointAddWithSteps(curve CurveParams, p1x, p1y, p2x, p2y string) (*PointOpResult, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}
	P, err := parseXY(p1x, p1y)
	if err != nil {
		return nil, fmt.Errorf("первая точка: %w", err)
	}
	Q, err := parseXY(p2x, p2y)
	if err != nil {
		return nil, fmt.Errorf("вторая точка: %w", err)
	}
	reducePoint(cc.p, P)
	reducePoint(cc.p, Q)
	if !onCurve(cc.p, cc.a, cc.b, P) || !onCurve(cc.p, cc.a, cc.b, Q) {
		return nil, errors.New("одна из точек не лежит на кривой")
	}

	steps := []Step{
		{
			Title: "Входные точки",
			Detail: fmt.Sprintf(
				"Кривая y² = x³ + %s·x + %s (mod %s).\nP = %s\nQ = %s\n\n"+
					"Формулы сложения (P ≠ Q):\n"+
					"x₃ = ((y₂ − y₁)/(x₂ − x₁))² − x₁ − x₂\n"+
					"y₃ = −y₁ + ((y₂ − y₁)/(x₂ − x₁))·(x₁ − x₃)",
				cc.a.String(), cc.b.String(), cc.p.String(),
				fmtPoint(P), fmtPoint(Q),
			),
		},
	}

	R, err := addBI(cc.p, cc.a, P, Q)
	if err != nil {
		return nil, err
	}

	if R.inf {
		steps = append(steps, Step{
			Title:  "Результат",
			Detail: "P + Q = O (точка на бесконечности). Точки взаимно противоположны.",
		})
		return &PointOpResult{Inf: true, Steps: steps}, nil
	}

	steps = append(steps, Step{
		Title: "Сложение",
		Detail: fmt.Sprintf(
			"Использованы формулы сложения точек Вейерштрасса.\nРезультат: P + Q = %s",
			fmtPoint(R),
		),
	})

	return &PointOpResult{
		X: R.x.String(), Y: R.y.String(), Steps: steps,
	}, nil
}

// ScalarMulWithSteps вычисляет k·P с шагами.
func ScalarMulWithSteps(curve CurveParams, kStr, px, py string) (*PointOpResult, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}
	k, ok := new(big.Int).SetString(kStr, 10)
	if !ok || k.Sign() < 0 {
		return nil, errors.New("некорректный скаляр k")
	}
	P, err := parseXY(px, py)
	if err != nil {
		return nil, err
	}
	reducePoint(cc.p, P)
	if !onCurve(cc.p, cc.a, cc.b, P) {
		return nil, errors.New("точка не лежит на кривой")
	}

	steps := []Step{
		{
			Title: "Вход",
			Detail: fmt.Sprintf(
				"Вычисляем k·P, где k = %s, P = %s.\n\n"+
					"Метод повторного возведения в квадрат (double-and-add):\n"+
					"1. Двоичное представление k = b_t…b_0\n"+
					"2. Вычислить 2P, 4P, …, 2^t P\n"+
					"3. Сложить те 2^i P, для которых b_i = 1\n\n"+
					"Формула удвоения:\n"+
					"x₃ = ((3x₁² + a)/(2y₁))² − 2x₁\n"+
					"y₃ = −y₁ + ((3x₁² + a)/(2y₁))·(x₁ − x₃)",
				k.String(), fmtPoint(P),
			),
		},
	}

	R, err := scalarMulBI(cc.p, cc.a, k, P)
	if err != nil {
		return nil, err
	}

	if R.inf {
		steps = append(steps, Step{
			Title:  "Результат",
			Detail: fmt.Sprintf("%s · P = O", k.String()),
		})
		return &PointOpResult{Inf: true, Steps: steps}, nil
	}

	steps = append(steps, Step{
		Title:  "Результат",
		Detail: fmt.Sprintf("%s · P = %s", k.String(), fmtPoint(R)),
	})

	return &PointOpResult{
		X: R.x.String(), Y: R.y.String(), Steps: steps,
	}, nil
}

// ECDH — протокол Диффи–Хеллмана на эллиптической кривой.
// Алиса и Боб выбирают секреты, обмениваются открытыми точками и получают общий секрет.
func ECDH(curve CurveParams) (*ECDHResult, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}

	// Секреты Алисы и Боба
	a, err := randScalar(cc.n)
	if err != nil {
		return nil, err
	}
	b, err := randScalar(cc.n)
	if err != nil {
		return nil, err
	}

	// Открытые точки
	QA, err := scalarMulBI(cc.p, cc.a, a, cc.G)
	if err != nil {
		return nil, err
	}
	QB, err := scalarMulBI(cc.p, cc.a, b, cc.G)
	if err != nil {
		return nil, err
	}

	// Общий секрет: Алиса считает a·QB, Боб — b·QA
	sharedA, err := scalarMulBI(cc.p, cc.a, a, QB)
	if err != nil {
		return nil, err
	}
	sharedB, err := scalarMulBI(cc.p, cc.a, b, QA)
	if err != nil {
		return nil, err
	}

	if !pointsEqual(sharedA, sharedB) {
		return nil, errors.New("общий секрет не совпал (ошибка реализации)")
	}

	steps := []Step{
		{
			Title: "Кривая и базовая точка",
			Detail: fmt.Sprintf(
				"y² = x³ + %s·x + %s (mod %s), G = %s, порядок n = %s.",
				cc.a.String(), cc.b.String(), cc.p.String(),
				fmtPoint(cc.G), cc.n.String(),
			),
		},
		{
			Title: "Секреты",
			Detail: fmt.Sprintf(
				"Алиса выбирает a = %s.\nБоб выбирает b = %s.",
				a.String(), b.String(),
			),
		},
		{
			Title: "Открытые точки",
			Detail: fmt.Sprintf(
				"Алиса публикует QA = a·G = %s.\nБоб публикует QB = b·G = %s.",
				fmtPoint(QA), fmtPoint(QB),
			),
		},
		{
			Title: "Общий секрет",
			Detail: fmt.Sprintf(
				"Алиса вычисляет a·QB = %s.\nБоб вычисляет b·QA = %s.\nТочки совпадают — это общий секрет S = (a·b)·G.",
				fmtPoint(sharedA), fmtPoint(sharedB),
			),
		},
	}

	return &ECDHResult{
		AlicePriv: a.String(),
		AlicePubX: QA.x.String(), AlicePubY: QA.y.String(),
		BobPriv: b.String(),
		BobPubX: QB.x.String(), BobPubY: QB.y.String(),
		SharedX: sharedA.x.String(), SharedY: sharedA.y.String(),
		Steps: steps,
	}, nil
}
