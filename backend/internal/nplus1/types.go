package nplus1

// Step — шаг хода решения
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// PollardResult — результат метода Полларда p+1
type PollardResult struct {
	N        string `json:"n"`
	Factor   string `json:"factor,omitempty"`
	Cofactor string `json:"cofactor,omitempty"`
	B        int    `json:"b"`
	Success  bool   `json:"success"`
	Details  string `json:"details,omitempty"`
	Steps    []Step `json:"steps"`
}

// LucasResult — результат (n+1)-теста Люка
type LucasResult struct {
	N       string `json:"n"`
	IsPrime bool   `json:"isPrime"`
	Method  string `json:"method"` // "lucas_n1" (исторически n+1)
	P       string `json:"p,omitempty"`
	Q       string `json:"q,omitempty"`
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}
