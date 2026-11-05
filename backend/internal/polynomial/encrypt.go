package polynomial

import "errors"

// Encrypt: c = r·h + m  в кольце Z_q[x]/(x^n−1).
// message кодируется в многочлен m с малыми коэффициентами.
//
// TODO:
//  1. m[i] = message[i] mod 3 (или подобное) для i < n.
//  2. Случайный малый r.
//  3. c = Add(Mul(r, h, n, q), m, q).
//  4. Steps.
func Encrypt(message string, n, q int, h []int) (*EncryptResult, error) {
	if message == "" || n <= 0 || len(h) == 0 {
		return nil, errors.New("нужны message, n, h")
	}
	// TODO: реализовать шифрование
	_ = q
	return nil, errors.New("polynomial.Encrypt: not implemented")
}

// Decrypt (учебный вариант): a = f·c, центрирование коэффициентов mod q.
//
// TODO:
//  1. a = Mul(f, cipher, n, q)
//  2. Центрировать в (−q/2, q/2]
//  3. Попытаться восстановить текст / вернуть коэффициенты + Steps
func Decrypt(cipher []int, n, q int, f []int) (*DecryptResult, error) {
	if len(cipher) == 0 || len(f) == 0 {
		return nil, errors.New("нужны cipher и f")
	}
	// TODO: реализовать расшифрование
	_ = n
	_ = q
	return nil, errors.New("polynomial.Decrypt: not implemented")
}
