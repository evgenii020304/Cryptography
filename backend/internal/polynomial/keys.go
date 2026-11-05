package polynomial

import "errors"

// Generate создаёт параметры учебной схемы на многочленах.
//
// Идея (упрощённая, близкая к NTRU-подобным схемам):
//   - кольцо R = Z_q[x] / (x^n − 1)
//   - секрет f с малыми коэффициентами
//   - g с малыми коэффициентами
//   - открытый h = g * f^{-1}  (mod q)  — если обратный существует
//
// TODO (минимальный учебный вариант):
//  1. Зафиксировать n, q (например n=8, q=67) или принять из аргументов.
//  2. Случайные малые f, g (коэффициенты ∈ {−1,0,1}).
//  3. Упрощённо: h = g (без инверсии) ИЛИ реализовать инверсию f в кольце.
//  4. KeyPair + Steps с ToString(f), ToString(h).
func Generate(n, q int) (*KeyPair, error) {
	if n < 2 || q < 3 {
		return nil, errors.New("n ≥ 2, q ≥ 3")
	}
	// TODO: реализовать генерацию
	return nil, errors.New("polynomial.Generate: not implemented")
}
