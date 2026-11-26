package ec

import (
	"errors"
	"fmt"
	"math/big"
)

type parsedCurve struct {
	p, a, b, n *big.Int
	G          *biPoint
}

func parseCurve(curve CurveParams) (*parsedCurve, error) {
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
	if p.Cmp(big.NewInt(2)) <= 0 {
		return nil, errors.New("p должно быть > 2")
	}
	G, err := parseXY(curve.Gx, curve.Gy)
	if err != nil {
		return nil, fmt.Errorf("базовая точка G: %w", err)
	}
	reducePoint(p, G)
	if !onCurve(p, a, b, G) {
		return nil, errors.New("G не лежит на кривой y² = x³ + ax + b")
	}

	var n *big.Int
	if curve.N != "" {
		n, ok = new(big.Int).SetString(curve.N, 10)
		if !ok || n.Sign() <= 0 {
			return nil, errors.New("ошибка парсинга порядка n")
		}
	} else {
		ord, err := orderOf(p, a, G, int(p.Int64())+40)
		if err != nil {
			return nil, err
		}
		n = big.NewInt(int64(ord))
	}

	return &parsedCurve{p: p, a: a, b: b, n: n, G: G}, nil
}

func encodeMessage(message string, n *big.Int) *big.Int {
	var sum int64
	for _, c := range message {
		sum += int64(c)
	}
	mod := new(big.Int).Sub(n, big.NewInt(1)) // n−1
	if mod.Sign() <= 0 {
		return big.NewInt(1)
	}
	m := new(big.Int).Mod(big.NewInt(sum), mod)
	m.Add(m, big.NewInt(1)) // 1 .. n−1, чтобы M ≠ O
	return m
}

// Encrypt — EC-ElGamal на точке.
//
// Сообщение для toy-кривой сжимается в целое m ∈ [1, n−1], затем M = m·G.
//
//	C1 = k·G
//	C2 = M + k·Q
//
// Получатель восстановит M = C2 − d·C1.
func Encrypt(message string, curve CurveParams, pubX, pubY string) (*EncryptResult, error) {
	if message == "" {
		return nil, errors.New("пустое сообщение")
	}
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}
	Q, err := parseXY(pubX, pubY)
	if err != nil {
		return nil, fmt.Errorf("открытый ключ Q: %w", err)
	}
	reducePoint(cc.p, Q)
	if Q.inf || !onCurve(cc.p, cc.a, cc.b, Q) {
		return nil, errors.New("Q не лежит на кривой")
	}

	mBI := encodeMessage(message, cc.n)
	M, err := scalarMulBI(cc.p, cc.a, mBI, cc.G)
	if err != nil {
		return nil, err
	}

	var k *big.Int
	var C1, kQ, C2 *biPoint
	for attempt := 0; attempt < 32; attempt++ {
		k, err = randScalar(cc.n)
		if err != nil {
			return nil, err
		}
		C1, err = scalarMulBI(cc.p, cc.a, k, cc.G)
		if err != nil {
			return nil, err
		}
		kQ, err = scalarMulBI(cc.p, cc.a, k, Q)
		if err != nil {
			return nil, err
		}
		C2, err = addBI(cc.p, cc.a, M, kQ)
		if err != nil {
			return nil, err
		}
		if !C1.inf && !C2.inf {
			break
		}
	}
	if C1 == nil || C2 == nil || C1.inf || C2.inf {
		return nil, errors.New("не удалось выбрать сеансовый k (C1 или C2 = O)")
	}

	return &EncryptResult{
		C1X: C1.x.String(), C1Y: C1.y.String(),
		C2X: C2.x.String(), C2Y: C2.y.String(),
		MVal: mBI.String(),
		Steps: []Step{
			{
				Title: "Кодирование сообщения в точку",
				Detail: fmt.Sprintf(
					"Текст %q сжимаем в m ∈ [1, n−1]: m = %s (учебное ограничение малой кривой). "+
						"Точка сообщения: M = m·G = %s.",
					message, mBI.String(), fmtPoint(M),
				),
			},
			{
				Title: "Сеансовый скаляр k",
				Detail: fmt.Sprintf(
					"Случайный k ∈ [1, n−1]: k = %s. Для каждого сообщения — новый k.",
					k.String(),
				),
			},
			{
				Title: "C₁ = k · G",
				Detail: fmt.Sprintf(
					"C₁ = %s. Получатель вычислит d·C₁ = d·k·G = k·Q.",
					fmtPoint(C1),
				),
			},
			{
				Title: "C₂ = M + k · Q",
				Detail: fmt.Sprintf(
					"k·Q = %s, C₂ = M + k·Q = %s. Шифротекст — пара точек (C₁, C₂).",
					fmtPoint(kQ), fmtPoint(C2),
				),
			},
		},
	}, nil
}

// Decrypt восстанавливает M = C2 − d·C1 и ищет m перебором m·G.
func Decrypt(c1x, c1y, c2x, c2y string, curve CurveParams, priv string) (*DecryptResult, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}
	d, ok := new(big.Int).SetString(priv, 10)
	if !ok || d.Sign() <= 0 {
		return nil, errors.New("ошибка парсинга d")
	}
	d.Mod(d, cc.n)
	if d.Sign() == 0 {
		return nil, errors.New("d ≡ 0 (mod n)")
	}

	C1, err := parseXY(c1x, c1y)
	if err != nil {
		return nil, fmt.Errorf("C1: %w", err)
	}
	C2, err := parseXY(c2x, c2y)
	if err != nil {
		return nil, fmt.Errorf("C2: %w", err)
	}
	reducePoint(cc.p, C1)
	reducePoint(cc.p, C2)
	if !onCurve(cc.p, cc.a, cc.b, C1) || !onCurve(cc.p, cc.a, cc.b, C2) {
		return nil, errors.New("C1 или C2 не лежат на кривой")
	}

	dC1, err := scalarMulBI(cc.p, cc.a, d, C1)
	if err != nil {
		return nil, err
	}
	M, err := addBI(cc.p, cc.a, C2, negBI(cc.p, dC1))
	if err != nil {
		return nil, err
	}

	n64 := cc.n.Int64()
	var found int64
	for m := int64(1); m < n64; m++ {
		cand, err := scalarMulBI(cc.p, cc.a, big.NewInt(m), cc.G)
		if err != nil {
			continue
		}
		if pointsEqual(cand, M) {
			found = m
			break
		}
	}

	steps := []Step{
		{
			Title: "Вычисление d · C₁",
			Detail: fmt.Sprintf(
				"d·C₁ = d·(k·G) = k·(d·G) = k·Q = %s.",
				fmtPoint(dC1),
			),
		},
		{
			Title:  "Снятие маски M = C₂ − d·C₁",
			Detail: fmt.Sprintf("C₂ = M + k·Q, поэтому M = C₂ − d·C₁ = %s.", fmtPoint(M)),
		},
	}
	if found == 0 {
		steps = append(steps, Step{
			Title:  "Декодирование m",
			Detail: fmt.Sprintf("Перебор m·G для m = 1..%d не нашёл совпадения с M.", n64-1),
		})
		return &DecryptResult{Steps: steps}, errors.New("не удалось восстановить m")
	}
	steps = append(steps, Step{
		Title: "Декодирование m",
		Detail: fmt.Sprintf(
			"Ищем m, для которого m·G = M. Найдено m = %d (учебный перебор по группе порядка n).",
			found,
		),
	})

	return &DecryptResult{
		MVal:  fmt.Sprintf("%d", found),
		Steps: steps,
	}, nil
}
