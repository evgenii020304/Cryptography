package ec

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Generate создаёт ключи EC-ElGamal на учебной кривой
//
//	y² = x³ + 2x + 2  (mod 17),   G = (5, 1).
//
// Малый модуль — только для демонстрации арифметики точек и схемы.
// На практике берут кривые NIST / Curve25519 с сотнями бит.
func Generate() (*KeyPair, error) {
	p := big.NewInt(17)
	a := big.NewInt(2)
	b := big.NewInt(2)
	G := &biPoint{x: big.NewInt(5), y: big.NewInt(1)}

	// секрет d ∈ [1, 15]
	d, err := rand.Int(rand.Reader, big.NewInt(15))
	if err != nil {
		return nil, err
	}
	d.Add(d, big.NewInt(1))

	// открытый ключ Q = d · G (скалярное умножение)
	Q, err := scalarMulBI(p, a, d, G)
	if err != nil {
		return nil, err
	}
	if Q.inf {
		return nil, fmt.Errorf("Q = O, повторите генерацию")
	}

	curve := CurveParams{
		P: p.String(), A: a.String(), B: b.String(),
		Gx: G.x.String(), Gy: G.y.String(), N: "19",
	}

	return &KeyPair{
		Curve: curve,
		Priv:  d.String(),
		PubX:  Q.x.String(),
		PubY:  Q.y.String(),
		Steps: []Step{
			{
				Title: "Выбор кривой",
				Detail: "Работаем на короткой учебной кривой Вейерштрасса y² = x³ + a x + b (mod p) " +
					"с параметрами a = 2, b = 2, p = 17. Уравнение задаёт группу точек (плюс точка в бесконечности O).",
			},
			{
				Title:  "Базовая точка G",
				Detail: "Фиксируем генератор (точку большого порядка) G = (5, 1). Все открытые ключи — кратные G.",
			},
			{
				Title: "Секретный скаляр d",
				Detail: fmt.Sprintf(
					"Случайно выбираем d ∈ [1, 15]: d = %s. Стойкость реальных схем — задача дискретного логарифма на ЭК: по Q = d·G найти d.",
					d.String(),
				),
			},
			{
				Title: "Открытый ключ Q = d · G",
				Detail: fmt.Sprintf(
					"Скалярное умножение (double-and-add): Q = %s. Публикуются параметры кривой и точка Q.",
					fmtPoint(Q),
				),
			},
		},
	}, nil
}
