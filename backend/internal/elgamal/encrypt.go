package elgamal

import "errors"

// Encrypt: a = g^k mod p, b = m * y^k mod p.
// message — текст; p, g, y — открытый ключ (строки).
//
// TODO:
//  1. Распарсить p, g, y через SetString.
//  2. m = SetBytes([]byte(message)); проверить m < p.
//  3. Случайный k ∈ (1, p−1), желательно gcd(k, p−1)=1.
//  4. a = g^k mod p, b = m * y^k mod p.
//  5. Steps + return EncryptResult.
func Encrypt(message, pStr, gStr, yStr string) (*EncryptResult, error) {
	if message == "" || pStr == "" || gStr == "" || yStr == "" {
		return nil, errors.New("нужны message, p, g, y")
	}
	// TODO: реализовать шифрование Эль-Гамаля
	return nil, errors.New("elgamal.Encrypt: not implemented")
}

// Decrypt: m = b * (a^x)^{-1} mod p.
//
// TODO:
//  1. Распарсить a, b, p, x.
//  2. s = a^x mod p.
//  3. m = b * ModInverse(s, p) mod p.
//  4. plaintext = string(m.Bytes()).
//  5. Steps + return DecryptResult.
func Decrypt(aStr, bStr, pStr, xStr string) (*DecryptResult, error) {
	if aStr == "" || bStr == "" || pStr == "" || xStr == "" {
		return nil, errors.New("нужны a, b, p, x")
	}
	// TODO: реализовать расшифрование Эль-Гамаля
	return nil, errors.New("elgamal.Decrypt: not implemented")
}
