package mersenne

// Step — шаг хода решения для фронта
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// NumberResult — значение числа Мерсена M_p = 2^p − 1
type NumberResult struct {
	P     int    `json:"p"`
	Value string `json:"value"` // 2^p - 1 как строка
	Bits  int    `json:"bits"`
	Steps []Step `json:"steps"`
}

// PrimalityResult — проверка простоты M_p (Люка–Лемера)
type PrimalityResult struct {
	P       int    `json:"p"`
	IsPrime bool   `json:"isPrime"`
	Method  string `json:"method"`
	Value   string `json:"value,omitempty"`
	Details string `json:"details,omitempty"`
	Steps   []Step `json:"steps"`
}

// ListResult — список известных/проверенных показателей
type ListResult struct {
	Exponents []int  `json:"exponents"`
	Note      string `json:"note"`
	Steps     []Step `json:"steps"`
}
