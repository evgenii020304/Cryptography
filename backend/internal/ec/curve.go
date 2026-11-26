package ec

// Арифметика точек эллиптической кривой Вейерштрасса
//
//	y² = x³ + a x + b  (mod p)
//
// Точка на бесконечности O — нейтральный элемент группы.
// Формулы сложения не зависят от b (это важно для invalid-curve атаки).

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// Point — точка на кривой (Infinity → O)
type Point struct {
	X, Y     string
	Infinity bool
}

type biPoint struct {
	x, y *big.Int
	inf  bool
}

func infPoint() *biPoint {
	return &biPoint{inf: true}
}

func clonePoint(P *biPoint) *biPoint {
	if P == nil || P.inf {
		return infPoint()
	}
	return &biPoint{x: new(big.Int).Set(P.x), y: new(big.Int).Set(P.y)}
}

func pointsEqual(P, Q *biPoint) bool {
	if P.inf || Q.inf {
		return P.inf && Q.inf
	}
	return P.x.Cmp(Q.x) == 0 && P.y.Cmp(Q.y) == 0
}

func parsePoint(P Point) (*biPoint, error) {
	if P.Infinity {
		return infPoint(), nil
	}
	x, ok := new(big.Int).SetString(P.X, 10)
	if !ok {
		return nil, errors.New("некорректная координата x")
	}
	y, ok := new(big.Int).SetString(P.Y, 10)
	if !ok {
		return nil, errors.New("некорректная координата y")
	}
	return &biPoint{x: x, y: y}, nil
}

func parseXY(xStr, yStr string) (*biPoint, error) {
	x, ok := new(big.Int).SetString(xStr, 10)
	if !ok {
		return nil, errors.New("некорректная координата x")
	}
	y, ok := new(big.Int).SetString(yStr, 10)
	if !ok {
		return nil, errors.New("некорректная координата y")
	}
	return &biPoint{x: x, y: y}, nil
}

func (pt *biPoint) toPoint() *Point {
	if pt.inf {
		return &Point{Infinity: true}
	}
	return &Point{X: pt.x.String(), Y: pt.y.String()}
}

func modP(n, p *big.Int) *big.Int {
	return new(big.Int).Mod(n, p)
}

func reducePoint(p *big.Int, P *biPoint) {
	if P.inf {
		return
	}
	P.x = modP(P.x, p)
	P.y = modP(P.y, p)
}

// onCurve проверяет y² ≡ x³ + ax + b (mod p). O считается лежащей на кривой.
func onCurve(p, a, b *big.Int, P *biPoint) bool {
	if P.inf {
		return true
	}
	lhs := modP(new(big.Int).Mul(P.y, P.y), p)
	rhs := new(big.Int).Mul(P.x, P.x)
	rhs.Mul(rhs, P.x)
	rhs.Add(rhs, new(big.Int).Mul(a, P.x))
	rhs.Add(rhs, b)
	rhs.Mod(rhs, p)
	return lhs.Cmp(rhs) == 0
}

func discriminant(p, a, b *big.Int) *big.Int {
	// Δ = −16(4a³ + 27b²)
	a3 := new(big.Int).Exp(a, big.NewInt(3), nil)
	a3.Mul(a3, big.NewInt(4))
	b2 := new(big.Int).Mul(b, b)
	b2.Mul(b2, big.NewInt(27))
	inner := new(big.Int).Add(a3, b2)
	d := new(big.Int).Mul(inner, big.NewInt(-16))
	return modP(d, p)
}

func addBI(p, a *big.Int, P, Q *biPoint) (*biPoint, error) {
	if P.inf {
		return clonePoint(Q), nil
	}
	if Q.inf {
		return clonePoint(P), nil
	}

	// P = −Q → O  (одинаковый x, сумма y ≡ 0)
	if P.x.Cmp(Q.x) == 0 {
		sumY := modP(new(big.Int).Add(P.y, Q.y), p)
		if sumY.Sign() == 0 {
			return infPoint(), nil
		}
	}

	var lam *big.Int
	if P.x.Cmp(Q.x) == 0 && P.y.Cmp(Q.y) == 0 {
		// удвоение: λ = (3x² + a) / (2y)
		if P.y.Sign() == 0 {
			return infPoint(), nil
		}
		num := new(big.Int).Mul(P.x, P.x)
		num.Mul(num, big.NewInt(3))
		num.Add(num, a)
		num = modP(num, p)
		den := modP(new(big.Int).Mul(big.NewInt(2), P.y), p)
		inv, err := number.ModInverse(den, p)
		if err != nil {
			return nil, errors.New("нет обратного при удвоении (2y и p не взаимно просты)")
		}
		lam = modP(new(big.Int).Mul(num, inv), p)
	} else {
		// λ = (y2 − y1) / (x2 − x1)
		num := modP(new(big.Int).Sub(Q.y, P.y), p)
		den := modP(new(big.Int).Sub(Q.x, P.x), p)
		inv, err := number.ModInverse(den, p)
		if err != nil {
			return nil, errors.New("нет обратного при сложении (x2−x1 и p не взаимно просты)")
		}
		lam = modP(new(big.Int).Mul(num, inv), p)
	}

	// x3 = λ² − x1 − x2
	x3 := modP(new(big.Int).Mul(lam, lam), p)
	x3 = modP(new(big.Int).Sub(x3, P.x), p)
	x3 = modP(new(big.Int).Sub(x3, Q.x), p)
	// y3 = λ(x1 − x3) − y1
	y3 := modP(new(big.Int).Mul(lam, modP(new(big.Int).Sub(P.x, x3), p)), p)
	y3 = modP(new(big.Int).Sub(y3, P.y), p)

	return &biPoint{x: x3, y: y3}, nil
}

// Add складывает две точки на y² = x³ + ax + b (mod p).
func Add(pStr, aStr string, P, Q Point) (*Point, error) {
	p, ok := new(big.Int).SetString(pStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	a, ok := new(big.Int).SetString(aStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	Pb, err := parsePoint(P)
	if err != nil {
		return nil, err
	}
	Qb, err := parsePoint(Q)
	if err != nil {
		return nil, err
	}
	R, err := addBI(p, a, Pb, Qb)
	if err != nil {
		return nil, err
	}
	return R.toPoint(), nil
}

func scalarMulBI(p, a, k *big.Int, P *biPoint) (*biPoint, error) {
	if P.inf || k.Sign() == 0 {
		return infPoint(), nil
	}
	if k.Sign() < 0 {
		return nil, errors.New("отрицательный скаляр")
	}

	R := infPoint()
	Q := clonePoint(P)
	e := new(big.Int).Set(k)
	for e.Sign() > 0 {
		if e.Bit(0) == 1 {
			var err error
			R, err = addBI(p, a, R, Q)
			if err != nil {
				return nil, err
			}
		}
		var err error
		Q, err = addBI(p, a, Q, Q)
		if err != nil {
			return nil, err
		}
		e.Rsh(e, 1)
	}
	return R, nil
}

// ScalarMul вычисляет k·P.
func ScalarMul(pStr, aStr, kStr string, P Point) (*Point, error) {
	p, ok := new(big.Int).SetString(pStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	a, ok := new(big.Int).SetString(aStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	k, ok := new(big.Int).SetString(kStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга k")
	}
	Pb, err := parsePoint(P)
	if err != nil {
		return nil, err
	}
	R, err := scalarMulBI(p, a, k, Pb)
	if err != nil {
		return nil, err
	}
	return R.toPoint(), nil
}

func negBI(p *big.Int, P *biPoint) *biPoint {
	if P.inf {
		return infPoint()
	}
	return &biPoint{x: new(big.Int).Set(P.x), y: modP(new(big.Int).Neg(P.y), p)}
}

func fmtPoint(pt *biPoint) string {
	if pt.inf {
		return "O"
	}
	return fmt.Sprintf("(%s, %s)", pt.x.String(), pt.y.String())
}

// orderOf — наименьшее k > 0 с k·P = O. Для учебной кривой порядок мал.
func orderOf(p, a *big.Int, P *biPoint, max int) (int, error) {
	if P.inf {
		return 1, nil
	}
	if max < 2 {
		max = 256
	}
	cur := clonePoint(P)
	for k := 1; k <= max; k++ {
		if cur.inf {
			return k, nil
		}
		next, err := addBI(p, a, cur, P)
		if err != nil {
			return 0, err
		}
		cur = next
	}
	return 0, errors.New("порядок точки не найден (увеличьте границу)")
}

func randScalar(n *big.Int) (*big.Int, error) {
	// k ∈ [1, n−1]
	max := new(big.Int).Sub(n, big.NewInt(1))
	if max.Sign() <= 0 {
		return nil, errors.New("порядок группы слишком мал")
	}
	k, err := rand.Int(rand.Reader, max)
	if err != nil {
		return nil, err
	}
	return k.Add(k, big.NewInt(1)), nil
}
