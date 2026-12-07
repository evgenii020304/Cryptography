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
