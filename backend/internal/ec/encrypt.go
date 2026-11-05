package ec

import "errors"

// Encrypt — EC-ElGamal.
// Сообщение кодируется в точку M (учебно: M = m·G для малого m).
//
//	C1 = k·G
//	C2 = M + k·Q
//
// TODO:
//   - Закодировать message → m (число) → M = m·G.
//   - Случайный k.
//   - C1 = ScalarMul(k, G), kQ = ScalarMul(k, Q), C2 = Add(M, kQ).
//   - Steps.
func Encrypt(message string, curve CurveParams, pubX, pubY string) (*EncryptResult, error) {
	if message == "" {
		return nil, errors.New("пустое сообщение")
	}
	// TODO: реализовать EC-ElGamal шифрование
	_ = pubX
	_ = pubY
	_ = curve
	return nil, errors.New("ec.Encrypt: not implemented")
}

// Decrypt: M = C2 − d·C1 = C2 + (−d·C1).
// Затем из M восстановить m (перебор m·G для учебного случая).
//
// TODO:
//   - dC1 = ScalarMul(d, C1)
//   - M = Add(C2, Neg(dC1))
//   - найти m: ScalarMul(m, G) == M
func Decrypt(c1x, c1y, c2x, c2y string, curve CurveParams, priv string) (*DecryptResult, error) {
	// TODO: реализовать EC-ElGamal расшифрование
	_ = c1x
	_ = c1y
	_ = c2x
	_ = c2y
	_ = curve
	_ = priv
	return nil, errors.New("ec.Decrypt: not implemented")
}
