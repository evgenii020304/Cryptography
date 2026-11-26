package number

import (
	"errors"
	"math/big"
)

// CRT решает систему сравнений по Китайской теореме об остатках:
//
//	x ≡ aᵢ (mod mᵢ),  i = 0..k-1
//
// Модули mᵢ должны быть попарно взаимно просты.
// Возвращает x в диапазоне 0 ≤ x < M, где M = ∏ mᵢ.
func CRT(remainders, moduli []*big.Int) (*big.Int, error) {
	if len(remainders) == 0 || len(remainders) != len(moduli) {
		return nil, errors.New("CRT: количество остатков и модулей должно совпадать и быть > 0")
	}

	// M = ∏ moduli
	M := big.NewInt(1)
	for _, m := range moduli {
		if m.Sign() <= 0 {
			return nil, errors.New("CRT: модули должны быть положительными")
		}
		M.Mul(M, m)
	}

	// Проверка попарной взаимной простоты
	for i := 0; i < len(moduli); i++ {
		for j := i + 1; j < len(moduli); j++ {
			g := GCD(moduli[i], moduli[j])
			if g.Cmp(big.NewInt(1)) != 0 {
				return nil, errors.New("CRT: модули не попарно взаимно просты")
			}
		}
	}

	x := big.NewInt(0)
	for i := range moduli {
		// Mᵢ = M / mᵢ
		Mi := new(big.Int).Div(M, moduli[i])

		// yᵢ = Mᵢ⁻¹ mod mᵢ
		yi, err := ModInverse(Mi, moduli[i])
		if err != nil {
			return nil, errors.New("CRT: не удалось найти обратный элемент")
		}

		// x += aᵢ · Mᵢ · yᵢ
		term := new(big.Int).Mul(remainders[i], Mi)
		term.Mul(term, yi)
		x.Add(x, term)
	}

	x.Mod(x, M)
	if x.Sign() < 0 {
		x.Add(x, M)
	}
	return x, nil
}
