package polynomial

import (
	"errors"
	"fmt"
)

// LectureResult — результат операции из лекции
type LectureResult struct {
	Poly   []int  `json:"poly,omitempty"`
	Degree int    `json:"degree,omitempty"`
	Weight int    `json:"weight,omitempty"`
	Monic  bool   `json:"monic,omitempty"`
	Text   string `json:"text,omitempty"`
	Steps  []Step `json:"steps"`
}

func parseCoeffs(s string) ([]int, error) {
	// "1,2,3" или "1 2 3" → [1,2,3] (младшая степень первой)
	var out []int
	cur := 0
	sign := 1
	has := false
	for _, c := range s + "," {
		switch {
		case c == '-' && !has:
			sign = -1
		case c >= '0' && c <= '9':
			cur = cur*10 + int(c-'0')
			has = true
		case c == ',' || c == ' ' || c == ';':
			if has {
				out = append(out, sign*cur)
				cur = 0
				sign = 1
				has = false
			}
		default:
			return nil, fmt.Errorf("некорректный коэффициент в %q", s)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("пустой многочлен")
	}
	return out, nil
}

func deg(p []int) int {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] != 0 {
			return i
		}
	}
	return -1
}

func weight(p []int) int {
	w := 0
	for _, c := range p {
		if c != 0 {
			w++
		}
	}
	return w
}

func isMonic(p []int) bool {
	d := deg(p)
	return d >= 0 && p[d] == 1
}

// DegreeInfo возвращает степень, вес и признак нормированности.
func DegreeInfo(coeffStr string, q int) (*LectureResult, error) {
	p, err := parseCoeffs(coeffStr)
	if err != nil {
		return nil, err
	}
	for i := range p {
		p[i] = modQ(p[i], q)
	}
	d := deg(p)
	w := weight(p)
	m := isMonic(p)
	text := fmt.Sprintf("deg = %d, вес = %d, нормированный = %v", d, w, m)
	return &LectureResult{
		Poly: p, Degree: d, Weight: w, Monic: m, Text: text,
		Steps: []Step{
			{Title: "Многочлен", Detail: fmt.Sprintf("f(x) = %s (mod %d)", ToString(p), q)},
			{Title: "Степень", Detail: fmt.Sprintf("deg f = %d — наибольшая степень с ненулевым коэффициентом", d)},
			{Title: "Вес", Detail: fmt.Sprintf("вес = %d — число ненулевых коэффициентов", w)},
			{Title: "Нормированный", Detail: fmt.Sprintf("старший коэффициент = 1: %v", m)},
		},
	}, nil
}

// AddPoly — сложение двух многочленов mod q.
func AddPoly(aStr, bStr string, q int) (*LectureResult, error) {
	a, err := parseCoeffs(aStr)
	if err != nil {
		return nil, err
	}
	b, err := parseCoeffs(bStr)
	if err != nil {
		return nil, err
	}
	r := Add(a, b, q)
	return &LectureResult{
		Poly: r, Text: ToString(r),
		Steps: []Step{
			{Title: "Сложение", Detail: fmt.Sprintf("f₁ = %s\nf₂ = %s\nf₁ + f₂ = %s (mod %d)", ToString(a), ToString(b), ToString(r), q)},
		},
	}, nil
}

// MulPoly — умножение в F[x] (не циклическое).
func MulPoly(aStr, bStr string, q int) (*LectureResult, error) {
	a, err := parseCoeffs(aStr)
	if err != nil {
		return nil, err
	}
	b, err := parseCoeffs(bStr)
	if err != nil {
		return nil, err
	}
	r := pMul(normalizePoly(a, q), normalizePoly(b, q), q)
	if r == nil {
		r = []int{0}
	}
	return &LectureResult{
		Poly: r, Text: ToString(r),
		Steps: []Step{
			{Title: "Умножение", Detail: fmt.Sprintf("f₁ = %s\nf₂ = %s\nf₁ · f₂ = %s (mod %d)", ToString(a), ToString(b), ToString(r), q)},
		},
	}, nil
}

// DivPoly — деление с остатком: f = q·g + r, deg r < deg g.
func DivPoly(fStr, gStr string, q int) (*LectureResult, error) {
	f, err := parseCoeffs(fStr)
	if err != nil {
		return nil, err
	}
	g, err := parseCoeffs(gStr)
	if err != nil {
		return nil, err
	}
	quo, rem, err := pDivMod(f, g, q)
	if err != nil {
		return nil, err
	}
	if quo == nil {
		quo = []int{0}
	}
	if rem == nil {
		rem = []int{0}
	}
	return &LectureResult{
		Poly: quo, Text: fmt.Sprintf("частное = %s, остаток = %s", ToString(quo), ToString(rem)),
		Steps: []Step{
			{Title: "Деление", Detail: fmt.Sprintf("f = %s\ng = %s\nf = q·g + r\nq = %s\nr = %s\ndeg r = %d < deg g = %d", ToString(f), ToString(g), ToString(quo), ToString(rem), deg(rem), deg(g))},
		},
	}, nil
}

// GCDPoly — НОД и линейное разложение.
func GCDPoly(aStr, bStr string, q int) (*LectureResult, error) {
	a, err := parseCoeffs(aStr)
	if err != nil {
		return nil, err
	}
	b, err := parseCoeffs(bStr)
	if err != nil {
		return nil, err
	}
	g, s, t, err := pExtGCD(a, b, q)
	if err != nil {
		return nil, err
	}
	if g == nil {
		g = []int{0}
	}
	return &LectureResult{
		Poly: g, Text: fmt.Sprintf("НОД = %s", ToString(g)),
		Steps: []Step{
			{Title: "НОД", Detail: fmt.Sprintf("f = %s\ng = %s\nНОД(f, g) = %s", ToString(a), ToString(b), ToString(g))},
			{Title: "Линейное разложение", Detail: fmt.Sprintf("u·f + v·g = НОД\n u = %s\nv = %s", ToString(s), ToString(t))},
		},
	}, nil
}

// InversePoly — обратный к f по модулю g.
func InversePoly(fStr, gStr string, q int) (*LectureResult, error) {
	f, err := parseCoeffs(fStr)
	if err != nil {
		return nil, err
	}
	g, err := parseCoeffs(gStr)
	if err != nil {
		return nil, err
	}
	gcd, s, _, err := pExtGCD(f, g, q)
	if err != nil {
		return nil, err
	}
	if len(gcd) != 1 {
		return nil, errors.New("НОД не константа — обратного нет")
	}
	invG, err := modInvInt(gcd[0], q)
	if err != nil {
		return nil, err
	}
	inv := make([]int, len(s))
	for i, c := range s {
		inv[i] = modQ(c*invG, q)
	}
	return &LectureResult{
		Poly: inv, Text: ToString(inv),
		Steps: []Step{
			{Title: "Обратный", Detail: fmt.Sprintf("f⁻¹ mod g = %s\n(проверка: f·f⁻¹ ≡ 1 (mod g))", ToString(inv))},
		},
	}, nil
}
