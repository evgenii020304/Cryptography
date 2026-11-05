package elgamal

// Step — шаг хода решения для фронта
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// KeyPair — ключи Эль-Гамаля
type KeyPair struct {
	P     string `json:"p"`
	G     string `json:"g"`
	X     string `json:"x"` // секрет
	Y     string `json:"y"` // y = g^x mod p
	Steps []Step `json:"steps"`
}

// EncryptResult — шифротекст (a, b)
type EncryptResult struct {
	A     string `json:"a"` // g^k mod p
	B     string `json:"b"` // m * y^k mod p
	Steps []Step `json:"steps"`
}

// DecryptResult — открытый текст
type DecryptResult struct {
	Plaintext string `json:"plaintext"`
	Steps     []Step `json:"steps"`
}
