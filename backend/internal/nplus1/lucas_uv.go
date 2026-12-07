package nplus1

import (
	"math/big"
)

// lucasUV вычисляет (U_k, V_k) последовательности Люка с параметрами P, Q
// по модулю n с помощью бинарного метода.
//
// Корректные формулы удвоения:
//
//	U_{2m}   = U_m · V_m
//	V_{2m}   = V_m² − 2·Q^m
//	U_{2m+1} = (P·U_{2m} + V_{2m}) · inv(2)
//	V_{2m+1} = (D·U_{2m} + P·V_{2m}) · inv(2)
//
// где D = P² − 4Q.
func lucasUV(k, P, Q, n *big.Int) (U, V *big.Int) {
	zero := big.NewInt(0)
	one := big.NewInt(1)
	two := big.NewInt(2)

	if k.Cmp(zero) == 0 {
		return big.NewInt(0), big.NewInt(2)
	}
	if k.Cmp(one) == 0 {
		return big.NewInt(1), new(big.Int).Set(P)
	}

	// n должно быть нечётным (в тесте простоты это так)
	inv2 := new(big.Int).ModInverse(two, n)
	if inv2 == nil {
		return big.NewInt(0), big.NewInt(0)
	}

	D := new(big.Int).Mul(P, P)
	fourQ := new(big.Int).Lsh(Q, 2)
	D.Sub(D, fourQ)

	// Начинаем с m = 1
	u := big.NewInt(1)
	v := new(big.Int).Set(P)
	qPow := new(big.Int).Set(Q) // Q^1

	bits := k.BitLen()

	for i := bits - 2; i >= 0; i-- {
		// Удвоение: m → 2m
		u2 := new(big.Int).Mul(u, v)
		u2.Mod(u2, n)

		v2 := new(big.Int).Mul(v, v)
		twoQ := new(big.Int).Lsh(qPow, 1)
		v2.Sub(v2, twoQ)
		v2.Mod(v2, n)
		if v2.Sign() < 0 {
			v2.Add(v2, n)
		}

		q2 := new(big.Int).Mul(qPow, qPow)
		q2.Mod(q2, n)

		u, v, qPow = u2, v2, q2

		if k.Bit(i) == 1 {
			// m → 2m+1
			// U_{m+1} = (P·U_m + V_m) * inv2
			u1 := new(big.Int).Mul(P, u)
			u1.Add(u1, v)
			u1.Mul(u1, inv2)
			u1.Mod(u1, n)

			// V_{m+1} = (D·U_m + P·V_m) * inv2
			v1 := new(big.Int).Mul(D, u)
			v1.Add(v1, new(big.Int).Mul(P, v))
			v1.Mul(v1, inv2)
			v1.Mod(v1, n)
			if v1.Sign() < 0 {
				v1.Add(v1, n)
			}

			q1 := new(big.Int).Mul(qPow, Q)
			q1.Mod(q1, n)

			u, v, qPow = u1, v1, q1
		}
	}

	return u, v
}
