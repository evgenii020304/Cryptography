package mersenne

import "errors"

// Compute возвращает M_p = 2^p − 1.
//
// TODO:
//  1. Проверить, что p > 1 (и желательно что p простое — иначе M_p составное).
//  2. Вычислить 2^p − 1 через math/big: big.NewInt(1).Lsh(..., p).Sub(..., 1).
//  3. Заполнить Steps (показатель p, формула, значение, число бит).
func Compute(p int) (*NumberResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}
	// TODO: реализовать вычисление M_p
	return nil, errors.New("mersenne.Compute: not implemented")
}

// LucasLehmer проверяет простоту M_p тестом Люка–Лемера.
//
// Алгоритм (для нечётного простого p):
//  1. M = 2^p − 1
//  2. s_0 = 4
//  3. s_{i+1} = s_i² − 2  (mod M),  i = 0 .. p−3
//  4. M простое  ⇔  s_{p−2} ≡ 0 (mod M)
//
// TODO:
//   - Отклонить чётные p (кроме p=2 → M=3 простое).
//   - Опционально проверить простоту самого p.
//   - Цикл с big.Int, шаги в Steps.
func LucasLehmer(p int) (*PrimalityResult, error) {
	if p < 2 {
		return nil, errors.New("p должно быть ≥ 2")
	}
	// TODO: реализовать тест Люка–Лемера
	return nil, errors.New("mersenne.LucasLehmer: not implemented")
}

// KnownExponents возвращает список показателей, для которых M_p — известные
// простые Мерсена (можно захардкодить учебный список: 2,3,5,7,13,17,19,31,...).
//
// TODO: заполнить слайс и Steps с пояснением.
func KnownExponents() (*ListResult, error) {
	// TODO: вернуть список
	return nil, errors.New("mersenne.KnownExponents: not implemented")
}
