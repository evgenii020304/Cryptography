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

// KeyPair — ключи на эллиптической кривой (для ECDH и атак на ECDLP)
type KeyPair struct {
	Curve CurveParams `json:"curve"`
	Priv  string      `json:"priv"` // d
	PubX  string      `json:"pubX"` // Q = d·G
	PubY  string      `json:"pubY"`
	Steps []Step      `json:"steps"`
}

// PointOpResult — результат операции над точками
type PointOpResult struct {
	X     string `json:"x,omitempty"`
	Y     string `json:"y,omitempty"`
	Inf   bool   `json:"inf,omitempty"`
	Steps []Step `json:"steps"`
}

// ECDHResult — результат протокола Диффи–Хеллмана на кривой
type ECDHResult struct {
	AlicePriv string `json:"alicePriv"`
	AlicePubX string `json:"alicePubX"`
	AlicePubY string `json:"alicePubY"`
	BobPriv   string `json:"bobPriv"`
	BobPubX   string `json:"bobPubX"`
	BobPubY   string `json:"bobPubY"`
	SharedX   string `json:"sharedX"`
	SharedY   string `json:"sharedY"`
	Steps     []Step `json:"steps"`
}

// AttackResult — результат атаки на ЭК
type AttackResult struct {
	Method  string `json:"method"`
	Secret  string `json:"secret,omitempty"`
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}
