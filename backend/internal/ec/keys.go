package ec

import (
	"fmt"
	"math/big"
)

// Кривая из лекций: y² = x³ + x + 1 (mod 23), G = (1, 7).
// Порядок группы #E(F_23) = 28.
const (
	toyP  = 23
	toyA  = 1
	toyB  = 1
	toyGx = 1
	toyGy = 7
	toyN  = 28
)

func toyCurve() (p, a, b, n *big.Int, G *biPoint) {
	p = big.NewInt(toyP)
	a = big.NewInt(toyA)
	b = big.NewInt(toyB)
	n = big.NewInt(toyN)
	G = &biPoint{x: big.NewInt(toyGx), y: big.NewInt(toyGy)}
	return
}

// Generate создаёт пару ключей на кривой (для ECDH и атак на ECDLP).
//
//	y² = x³ + x + 1  (mod 23),   G = (1, 7),   n = 28.
func Generate() (*KeyPair, error) {
	p, a, b, n, G := toyCurve()

	if disc := discriminant(p, a, b); disc.Sign() == 0 {
		return nil, fmt.Errorf("кривая сингулярна (Δ = 0)")
	}
	if !onCurve(p, a, b, G) {
		return nil, fmt.Errorf("G не лежит на кривой")
	}

	ord, err := orderOf(p, a, G, toyN+1)
	if err != nil {
		return nil, err
	}
	// Используем фактический порядок точки G (делит порядок группы #E).
	n = big.NewInt(int64(ord))

	// секрет d ∈ [1, n−1]
	d, err := randScalar(n)
	if err != nil {
		return nil, err
	}

	Q, err := scalarMulBI(p, a, d, G)
	if err != nil {
		return nil, err
	}
	if Q.inf {
		return nil, fmt.Errorf("Q = O, повторите генерацию")
	}
	if !onCurve(p, a, b, Q) {
		return nil, fmt.Errorf("Q не лежит на кривой")
	}

	curve := CurveParams{
		P: p.String(), A: a.String(), B: b.String(),
		Gx: G.x.String(), Gy: G.y.String(), N: n.String(),
	}

	return &KeyPair{
		Curve: curve,
		Priv:  d.String(),
		PubX:  Q.x.String(),
		PubY:  Q.y.String(),
		Steps: []Step{
			{
				Title: "Выбор кривой",
				Detail: fmt.Sprintf(
					"Кривая Вейерштрасса y² = x³ + ax + b (mod p): "+
						"a = %s, b = %s, p = %s. Дискриминант Δ ≠ 0, кривая несингулярна. "+
						"Порядок группы точек вместе с O: n = %s.",
					a.String(), b.String(), p.String(), n.String(),
				),
			},
			{
				Title: "Базовая точка G",
				Detail: fmt.Sprintf(
					"G = %s лежит на кривой. Порядок точки G равен %d (делит порядок группы #E = %d).\n"+
						"Все ключи — кратные G.",
					fmtPoint(G), ord, toyN,
				),
			},
			{
				Title: "Секретный скаляр d",
				Detail: fmt.Sprintf(
					"Случайно выбираем d ∈ [1, n−1] = [1, %d]: d = %s. "+
						"Стойкость — задача ECDLP: по Q = d·G найти d.",
					ord-1, d.String(),
				),
			},
			{
				Title: "Открытый ключ Q = d · G",
				Detail: fmt.Sprintf(
					"Скалярное умножение (double-and-add): Q = %s. "+
						"Публикуются (p, a, b, G, n) и точка Q.",
					fmtPoint(Q),
				),
			},
		},
	}, nil
}
