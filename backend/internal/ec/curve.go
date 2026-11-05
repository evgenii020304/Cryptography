package ec

import "errors"

// Point — точка на кривой (Infinity = true → точка на бесконечности O)
type Point struct {
	X, Y     string
	Infinity bool
}

// Add складывает две точки на кривой y² = x³ + ax + b (mod p).
//
// TODO:
//   - Распарсить координаты и параметры в *big.Int.
//   - Случаи: P=O, Q=O, P=−Q → O.
//   - Удвоение: λ = (3x²+a)/(2y); сложение: λ = (y2−y1)/(x2−x1).
//   - x3 = λ² − x1 − x2, y3 = λ(x1−x3) − y1.
func Add(p, a string, P, Q Point) (*Point, error) {
	// TODO: реализовать сложение точек
	return nil, errors.New("ec.Add: not implemented")
}

// ScalarMul вычисляет k·P (двойние-и-сложение).
//
// TODO: binary method — для каждого бита k: Q=2Q, если бит=1 то R=R+Q.
func ScalarMul(p, a, kStr string, P Point) (*Point, error) {
	// TODO: реализовать скалярное умножение
	return nil, errors.New("ec.ScalarMul: not implemented")
}
