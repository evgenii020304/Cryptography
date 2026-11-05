package nminus1

import "errors"

// FermatTest — простейший (n−1)-тест: a^{n−1} ≡ 1 (mod n).
//
// TODO:
//   - Проверить n > 1, нечётно (или отдельно n=2).
//   - Выбрать базу a (из запроса или 2).
//   - Exp: a^{n-1} mod n через big.Int.
//   - Если ≠ 1 → составное; если = 1 → «вероятно простое» (псевдопростые!).
//   - Steps с формулировкой малой теоремы Ферма.
func FermatTest(nStr string, aStr string) (*PrimalityN1Result, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}
	// TODO: реализовать тест Ферма
	return nil, errors.New("nminus1.FermatTest: not implemented")
}

// PocklingtonTest — достаточный признак простоты при известном разложении n−1.
//
// Условие (упрощённо): n−1 = F·R, gcd(F,R)=1, F > √n;
// если ∃ a: a^{n−1} ≡ 1 (mod n) и gcd(a^{(n−1)/q} − 1, n) = 1
// для каждого простого q | F, то n простое.
//
// TODO (углублённый вариант для портфолио):
//   - Принять n и факторизацию F (или список простых q | (n−1)).
//   - Проверить условия Поклингтона.
//   - Вернуть Steps.
func PocklingtonTest(nStr string, factorsJSON string) (*PrimalityN1Result, error) {
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}
	// TODO: реализовать тест Поклингтона
	_ = factorsJSON
	return nil, errors.New("nminus1.PocklingtonTest: not implemented")
}
