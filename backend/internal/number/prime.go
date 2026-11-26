package number

import "math/big"

// IsProbablyPrime проверяет, является ли n вероятностно простым.
//
// Использует тест Миллера–Рабина (встроенный в math/big).
// nchecks — количество раундов (рекомендуется 20–40 для учебных задач).
//
// Возвращает true, если n с высокой вероятностью простое.
func IsProbablyPrime(n *big.Int, nchecks int) bool {
	if n == nil || n.Sign() <= 0 {
		return false
	}
	if nchecks < 1 {
		nchecks = 20
	}
	return n.ProbablyPrime(nchecks)
}
