package ec

// Step — шаг хода решения
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// CurveParams — параметры кривой y² = x³ + ax + b (mod p)
type CurveParams struct {
	P  string `json:"p"`
	A  string `json:"a"`
	B  string `json:"b"`
	Gx string `json:"gx"` // базовая точка G
	Gy string `json:"gy"`
	N  string `json:"n,omitempty"` // порядок G (если известен)
}

// KeyPair — ключи EC-ElGamal / ECDH-подобные
type KeyPair struct {
	Curve CurveParams `json:"curve"`
	Priv  string      `json:"priv"` // d
	PubX  string      `json:"pubX"` // Q = d·G
	PubY  string      `json:"pubY"`
	Steps []Step      `json:"steps"`
}

// EncryptResult — пара точек (C1, C2)
type EncryptResult struct {
	C1X   string `json:"c1x"`
	C1Y   string `json:"c1y"`
	C2X   string `json:"c2x"`
	C2Y   string `json:"c2y"`
	MVal  string `json:"mVal,omitempty"` // если сообщение кодируется числом
	Steps []Step `json:"steps"`
}

// DecryptResult — результат расшифрования
type DecryptResult struct {
	Plaintext string `json:"plaintext,omitempty"`
	MVal      string `json:"mVal,omitempty"`
	Steps     []Step `json:"steps"`
}

// AttackResult — результат атаки на ЭК
type AttackResult struct {
	Method  string `json:"method"`
	Secret  string `json:"secret,omitempty"`
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}
