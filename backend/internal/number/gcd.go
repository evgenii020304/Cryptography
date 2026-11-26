package number

import "math/big"

// GCD возвращает наибольший общий делитель a и b.
//
// Реализован через ExtendedGCD (берётся только g).
// Для случаев, когда коэффициенты Безу не нужны.
func GCD(a, b *big.Int) *big.Int {
	g, _, _ := ExtendedGCD(a, b)
	return g
}
