package nminus1

import "errors"

// PollardPMinus1 — факторизация методом Полларда p−1.
//
// Идея: если у n есть простой делитель p, и p−1 является B-гладким
// (все простые множители ≤ B), то:
//
//  1. Выбрать базу a (часто a = 2).
//  2. Вычислить a^M mod n, где M = lcm(1,2,...,B) (или M = B!).
//  3. d = gcd(a^M − 1, n).
//  4. Если 1 < d < n — найден нетривиальный делитель.
//
// TODO:
//   - Распарсить n из строки в *big.Int.
//   - Построить M = lcm(1..B) или накапливать a = a^k mod n для k=2..B.
//   - d = gcd(a-1, n); разобрать случаи d=1 / d=n / успех.
//   - Записать подробные Steps.
//   - biprime: cofactor = n/d.
func PollardPMinus1(nStr string, B int) (*PollardResult, error) {
	if B < 2 {
		return nil, errors.New("граница B должна быть ≥ 2")
	}
	if nStr == "" {
		return nil, errors.New("нужно передать n")
	}
	// TODO: реализовать алгоритм Полларда p−1
	return nil, errors.New("nminus1.PollardPMinus1: not implemented")
}
