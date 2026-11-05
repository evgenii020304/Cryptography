package nminus1

// Step — шаг хода решения
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// PollardResult — результат метода Полларда p−1
type PollardResult struct {
	N        string `json:"n"`
	Factor   string `json:"factor,omitempty"`
	Cofactor string `json:"cofactor,omitempty"`
	B        int    `json:"b"` // граница гладкости
	Success  bool   `json:"success"`
	Details  string `json:"details,omitempty"`
	Steps    []Step `json:"steps"`
}

// PrimalityN1Result — тест, опирающийся на разложение n−1
type PrimalityN1Result struct {
	N       string `json:"n"`
	IsPrime bool   `json:"isPrime"`
	Method  string `json:"method"` // "fermat" | "pocklington" | "lucas_n1" и т.п.
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}
