package ec

import "errors"

// Generate создаёт ключи на учебной (или заданной) эллиптической кривой.
//
// Вариант A (учебный): зафиксировать малую кривую, например
//
//	y² = x³ + 2x + 2 (mod 17), G = (5, 1)
//
// Вариант B: генерировать p и искать кривую/точку (сложнее).
//
// TODO:
//  1. Задать CurveParams (p, a, b, G).
//  2. Случайный d ∈ [1, n−1] (n — порядок G, для toy — [1, p−1]).
//  3. Q = d·G через ScalarMul.
//  4. KeyPair + Steps.
func Generate() (*KeyPair, error) {
	// TODO: реализовать генерацию ключей на ЭК
	return nil, errors.New("ec.Generate: not implemented")
}
