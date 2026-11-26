package number

import (
	"errors"
	"math/big"
)

// ModInverse возвращает мультипликативный обратный к a по модулю m:
//
//	a · a⁻¹ ≡ 1 (mod m)
//
// Существует тогда и только тогда, когда gcd(a, m) = 1.
func ModInverse(a, m *big.Int) (*big.Int, error) {
	g, x, _ := ExtendedGCD(a, m)

	if g.Cmp(big.NewInt(1)) != 0 {
		return nil, errors.New("обратный элемент не существует: gcd(a, m) ≠ 1")
	}

	return new(big.Int).Mod(x, m), nil
}
