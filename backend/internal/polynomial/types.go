package polynomial

// Step — шаг хода решения
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// KeyPair — параметры в кольце Z_q[x] / (x^n − 1)
type KeyPair struct {
	N     int    `json:"n"`
	Q     int    `json:"q"`
	F     []int  `json:"f"` // секретный многочлен (коэффициенты)
	H     []int  `json:"h"` // открытый многочлен
	Steps []Step `json:"steps"`
}

// EncryptResult — шифротекст как коэффициенты c(x)
type EncryptResult struct {
	Cipher []int  `json:"cipher"`
	Steps  []Step `json:"steps"`
}

// DecryptResult — результат расшифрования
type DecryptResult struct {
	Coeffs    []int  `json:"coeffs"`
	Plaintext string `json:"plaintext,omitempty"`
	Steps     []Step `json:"steps"`
}

// AttackResult — результат атаки на многочленную схему
type AttackResult struct {
	Method  string `json:"method"`
	Found   bool   `json:"found"` // true — данные восстановлены
	Secret  string `json:"secret,omitempty"`
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}
