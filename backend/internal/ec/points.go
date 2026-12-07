package ec

import (
	"fmt"
	"math/big"
)

// PointsResult — список точек и порядок кривой
type PointsResult struct {
	Points []string `json:"points"`
	Order  int      `json:"order"`
	Steps  []Step   `json:"steps"`
}

// FindPoints находит все точки кривой y² = x³ + ax + b (mod p)
// и вычисляет порядок #E = 1 + число решений.
func FindPoints(curve CurveParams) (*PointsResult, error) {
	cc, err := parseCurve(curve)
	if err != nil {
		return nil, err
	}

	p64 := cc.p.Int64()
	if p64 > 200 {
		return nil, fmt.Errorf("p = %d слишком велико для полного перебора точек", p64)
	}

	var points []string
	count := 1 // точка O

	steps := []Step{
		{
			Title: "Кривая",
			Detail: fmt.Sprintf(
				"y² ≡ x³ + %s·x + %s (mod %s)\nΔ = 4a³ + 27b² ≠ 0 (mod p) — кривая гладкая.",
				cc.a.String(), cc.b.String(), cc.p.String(),
			),
		},
	}

	for x := int64(0); x < p64; x++ {
		// rhs = x³ + a·x + b mod p
		xb := big.NewInt(x)
		rhs := new(big.Int).Exp(xb, big.NewInt(3), cc.p)
		rhs.Add(rhs, new(big.Int).Mul(cc.a, xb))
		rhs.Add(rhs, cc.b)
		rhs.Mod(rhs, cc.p)

		// ищем y: y² ≡ rhs (mod p)
		var ys []int64
		for y := int64(0); y < p64; y++ {
			y2 := new(big.Int).Mul(big.NewInt(y), big.NewInt(y))
			y2.Mod(y2, cc.p)
			if y2.Cmp(rhs) == 0 {
				ys = append(ys, y)
			}
		}
		for _, y := range ys {
			points = append(points, fmt.Sprintf("(%d, %d)", x, y))
			count++
		}
	}

	points = append(points, "O")

	steps = append(steps, Step{
		Title: "Точки",
		Detail: fmt.Sprintf(
			"Найдено %d точек (включая O).\nПорядок группы #E = %d.\n\nТочки:\n%s",
			count, count, joinPoints(points),
		),
	})

	return &PointsResult{
		Points: points,
		Order:  count,
		Steps:  steps,
	}, nil
}

func joinPoints(pts []string) string {
	s := ""
	for i, p := range pts {
		if i > 0 {
			s += ", "
		}
		s += p
		if (i+1)%6 == 0 {
			s += "\n"
		}
	}
	return s
}
