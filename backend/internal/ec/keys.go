package ec

import (
	"fmt"
	"math/big"
)

// Учебная кривая: y² = x³ + 2x + 2 (mod 17), G = (5, 1).
// #E(F_17) = 19 — простое, поэтому любая точка ≠ O порождает всю группу.
const (
	toyP  = 17
	toyA  = 2
	toyB  = 2
	toyGx = 5
	toyGy = 1
	toyN  = 19
)

func toyCurve() (p, a, b, n *big.Int, G *biPoint) {
	p = big.NewInt(toyP)
	a = big.NewInt(toyA)
	b = big.NewInt(toyB)
	n = big.NewInt(toyN)
	G = &biPoint{x: big.NewInt(toyGx), y: big.NewInt(toyGy)}
	return
}

// Generate создаёт ключи EC-ElGamal на учебной кривой
//
//	y² = x³ + 2x + 2  (mod 17),   G = (5, 1),   n = 19.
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
	if ord != toyN {
		return nil, fmt.Errorf("ожидался порядок G = %d, получено %d", toyN, ord)
	}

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
					"Короткая учебная кривая Вейерштрасса y² = x³ + ax + b (mod p): "+
						"a = %s, b = %s, p = %s. Дискриминант Δ ≠ 0, кривая несингулярна. "+
						"Группа точек вместе с O имеет порядок n = %s (простое).",
					a.String(), b.String(), p.String(), n.String(),
				),
			},
			{
				Title: "Базовая точка G",
				Detail: fmt.Sprintf(
					"G = %s лежит на кривой, n·G = O, и n простое → ⟨G⟩ = E(F_p). "+
						"Все ключи — кратные G.",
					fmtPoint(G),
				),
			},
			{
				Title: "Секретный скаляр d",
				Detail: fmt.Sprintf(
					"Случайно выбираем d ∈ [1, n−1] = [1, %d]: d = %s. "+
						"Стойкость — задача ECDLP: по Q = d·G найти d.",
					toyN-1, d.String(),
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
