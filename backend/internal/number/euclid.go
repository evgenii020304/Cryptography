package number

import "math/big"

// ExtendedGCD возвращает g, x, y такие, что:
//
//	a·x + b·y = g,
//
// где g = НОД(a, b).
//
// Используется для нахождения модульного обратного
// и в различных теоретико-числовых алгоритмах.
func ExtendedGCD(a, b *big.Int) (g, x, y *big.Int) {
	oldR := new(big.Int).Set(a)
	r := new(big.Int).Set(b)

	oldS := big.NewInt(1)
	s := big.NewInt(0)

	oldT := big.NewInt(0)
	t := big.NewInt(1)

	zero := big.NewInt(0)

	for r.Cmp(zero) != 0 {
		q := new(big.Int).Quo(oldR, r)

		nextR := new(big.Int).Sub(oldR, new(big.Int).Mul(q, r))
		oldR, r = r, nextR

		nextS := new(big.Int).Sub(oldS, new(big.Int).Mul(q, s))
		oldS, s = s, nextS

		nextT := new(big.Int).Sub(oldT, new(big.Int).Mul(q, t))
		oldT, t = t, nextT
	}

	// Нормализация знака для отрицательных входов.
	if oldR.Sign() < 0 {
		oldR.Neg(oldR)
		oldS.Neg(oldS)
		oldT.Neg(oldT)
	}

	return oldR, oldS, oldT
}
