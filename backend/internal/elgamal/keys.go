package elgamal

import "errors"

// Generate создаёт пару ключей Эль-Гамаля.
// bits — битовая длина простого модуля p.
//
// Алгоритм:
//  1. Сгенерировать простое p (crypto/rand + ProbablyPrime / Prime).
//  2. Найти генератор g группы Z_p* (или элемент большого порядка).
//  3. Выбрать случайный секрет x ∈ (1, p−1).
//  4. y = g^x mod p.
//
// TODO:
//   - p через rand.Prime(rand.Reader, bits)
//   - g: перебор малых кандидатов, проверка g^{(p-1)/q} ≠ 1 для простых q | (p-1)
//     (упрощённо для учёбы: найти примитивный корень или зафиксировать g=2 при проверке)
//   - x случайный, y = new(big.Int).Exp(g, x, p)
//   - вернуть KeyPair со Steps
func Generate(bits int) (*KeyPair, error) {
	if bits < 16 {
		return nil, errors.New("bits должно быть ≥ 16")
	}
	// TODO: реализовать генерацию ключей Эль-Гамаля
	return nil, errors.New("elgamal.Generate: not implemented")
}
