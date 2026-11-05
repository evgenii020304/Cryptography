package ec

// Арифметика точек эллиптической кривой y² = x³ + a x + b (mod p).
// Точка на бесконечности O — нейтральный элемент группы.
// Сложение и удвоение — по стандартным формулам с λ; скалярное умножение — double-and-add.

import (
	"errors"
	"fmt"
	"math/big"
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

func parsePoint(P Point) (*biPoint, error) {
	if P.Infinity {
		return &biPoint{inf: true}, nil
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

func (pt *biPoint) toPoint() *Point {
	if pt.inf {
		return &Point{Infinity: true}
	}
	return &Point{X: pt.x.String(), Y: pt.y.String()}
}

func mod(n, p *big.Int) *big.Int {
	r := new(big.Int).Mod(n, p)
	if r.Sign() < 0 {
		r.Add(r, p)
	}
	return r
}

func addBI(p, a *big.Int, P, Q *biPoint) (*biPoint, error) {
	if P.inf {
		return &biPoint{x: new(big.Int).Set(Q.x), y: new(big.Int).Set(Q.y), inf: Q.inf}, nil
	}
	if Q.inf {
		return &biPoint{x: new(big.Int).Set(P.x), y: new(big.Int).Set(P.y)}, nil
	}

	// P = −Q → O
	if P.x.Cmp(Q.x) == 0 {
		sumY := mod(new(big.Int).Add(P.y, Q.y), p)
		if sumY.Sign() == 0 {
			return &biPoint{inf: true}, nil
		}
	}

	var lam *big.Int
	if P.x.Cmp(Q.x) == 0 && P.y.Cmp(Q.y) == 0 {
		// удвоение: λ = (3x² + a) / (2y)
		if P.y.Sign() == 0 {
			return &biPoint{inf: true}, nil
		}
		num := new(big.Int).Mul(P.x, P.x)
		num.Mul(num, big.NewInt(3))
		num.Add(num, a)
		num = mod(num, p)
		den := mod(new(big.Int).Mul(big.NewInt(2), P.y), p)
		inv := new(big.Int).ModInverse(den, p)
		if inv == nil {
			return nil, errors.New("нет обратного при удвоении")
		}
		lam = mod(new(big.Int).Mul(num, inv), p)
	} else {
		// λ = (y2 − y1) / (x2 − x1)
		num := mod(new(big.Int).Sub(Q.y, P.y), p)
		den := mod(new(big.Int).Sub(Q.x, P.x), p)
		inv := new(big.Int).ModInverse(den, p)
		if inv == nil {
			return nil, errors.New("нет обратного при сложении")
		}
		lam = mod(new(big.Int).Mul(num, inv), p)
	}

	// x3 = λ² − x1 − x2
	x3 := mod(new(big.Int).Mul(lam, lam), p)
	x3 = mod(new(big.Int).Sub(x3, P.x), p)
	x3 = mod(new(big.Int).Sub(x3, Q.x), p)
	// y3 = λ(x1 − x3) − y1
	y3 := mod(new(big.Int).Mul(lam, mod(new(big.Int).Sub(P.x, x3), p)), p)
	y3 = mod(new(big.Int).Sub(y3, P.y), p)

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
	R := &biPoint{inf: true}
	Q := &biPoint{x: new(big.Int).Set(P.x), y: new(big.Int).Set(P.y), inf: P.inf}
	e := new(big.Int).Set(k)
	if e.Sign() < 0 {
		return nil, errors.New("отрицательный скаляр")
	}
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
	if Pb.inf {
		return &Point{Infinity: true}, nil
	}
	R, err := scalarMulBI(p, a, k, Pb)
	if err != nil {
		return nil, err
	}
	return R.toPoint(), nil
}

func negBI(p *big.Int, P *biPoint) *biPoint {
	if P.inf {
		return &biPoint{inf: true}
	}
	return &biPoint{x: new(big.Int).Set(P.x), y: mod(new(big.Int).Neg(P.y), p)}
}

func fmtPoint(pt *biPoint) string {
	if pt.inf {
		return "O"
	}
	return fmt.Sprintf("(%s, %s)", pt.x.String(), pt.y.String())
}
