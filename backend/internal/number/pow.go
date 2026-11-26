package number

import "math/big"

// PowMod вычисляет base^exp mod modulus.
//
// Обёртка над big.Int.Exp для единообразного стиля
// и удобства использования в алгоритмах.
func PowMod(base, exp, modulus *big.Int) *big.Int {
	return new(big.Int).Exp(base, exp, modulus)
}
