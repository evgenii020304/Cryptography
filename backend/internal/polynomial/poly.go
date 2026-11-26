package polynomial

// Операции в кольце Z_q[x]/(x^n − 1) и вспомогательная арифметика
// в GF(q)[x], нужная для построения обратного многочлена (NTRU).

import (
	"errors"
	"fmt"
)

func trim(p []int) []int {
	for len(p) > 1 && p[len(p)-1] == 0 {
		p = p[:len(p)-1]
	}
	if len(p) == 0 {
		return []int{0}
	}
	return p
}

func modQ(x, q int) int {
	x %= q
	if x < 0 {
		x += q
	}
	return x
}

// Add — сложение многочленов mod q
func Add(a, b []int, q int) []int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	r := make([]int, n)
	for i := 0; i < n; i++ {
		ai, bi := 0, 0
		if i < len(a) {
			ai = a[i]
		}
		if i < len(b) {
			bi = b[i]
		}
		r[i] = modQ(ai+bi, q)
	}
	return trim(r)
}

// Mul — умножение в Z_q[x]/(x^n − 1)
func Mul(a, b []int, n, q int) []int {
	r := make([]int, n)
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			k := (i + j) % n
			r[k] = modQ(r[k]+a[i]*b[j], q)
		}
	}
	return r
}

// ToString — "3 + 2x − x^2"
func ToString(p []int) string {
	p = trim(append([]int(nil), p...))
	if len(p) == 1 && p[0] == 0 {
		return "0"
	}
	s := ""
	for i, c := range p {
		if c == 0 {
			continue
		}
		sign := "+"
		v := c
		if c < 0 {
			sign = "-"
			v = -c
		}
		var term string
		switch {
		case i == 0:
			term = fmt.Sprintf("%d", v)
		case i == 1 && v == 1:
			term = "x"
		case i == 1:
			term = fmt.Sprintf("%dx", v)
		case v == 1:
			term = fmt.Sprintf("x^%d", i)
		default:
			term = fmt.Sprintf("%dx^%d", v, i)
		}
		if s == "" {
			if sign == "-" {
				s = "-" + term
			} else {
				s = term
			}
		} else {
			s += " " + sign + " " + term
		}
	}
	if s == "" {
		return "0"
	}
	return s
}

// ------------------------------------------------------------------
// Арифметика в GF(q)[x]: нужна для обращения f по модулю x^n − 1.
// Все коэффициенты приводятся к 0..q−1; нулевой многочлен — nil.
// ------------------------------------------------------------------

func pTrim(p []int) []int {
	i := len(p) - 1
	for i >= 0 && p[i] == 0 {
		i--
	}
	if i < 0 {
		return nil
	}
	return p[:i+1]
}

func normalizePoly(p []int, q int) []int {
	out := make([]int, len(p))
	for i, c := range p {
		out[i] = modQ(c, q)
	}
	return out
}

func isZeroPoly(p []int) bool {
	for _, c := range p {
		if c != 0 {
			return false
		}
	}
	return true
}

// modInvInt — обратный к a по модулю m (m должно быть простым).
func modInvInt(a, m int) (int, error) {
	a = modQ(a, m)
	oldR, r := a, m
	oldS, s := 1, 0
	for r != 0 {
		q := oldR / r
		oldR, r = r, oldR-q*r
		oldS, s = s, oldS-q*s
	}
	if oldR != 1 {
		return 0, fmt.Errorf("нет обратного к %d по модулю %d (q должно быть простым)", a, m)
	}
	return modQ(oldS, m), nil
}

// pMul — обычное (не циклическое) умножение в GF(q)[x].
func pMul(a, b []int, q int) []int {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	r := make([]int, len(a)+len(b)-1)
	for i, ai := range a {
		if ai == 0 {
			continue
		}
		for j, bj := range b {
			r[i+j] = modQ(r[i+j]+ai*bj, q)
		}
	}
	return pTrim(r)
}

// pSub — разность a − b в GF(q)[x].
func pSub(a, b []int, q int) []int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	r := make([]int, n)
	for i := 0; i < n; i++ {
		ai, bi := 0, 0
		if i < len(a) {
			ai = a[i]
		}
		if i < len(b) {
			bi = b[i]
		}
		r[i] = modQ(ai-bi, q)
	}
	return pTrim(r)
}

// pDivMod — деление с остатком в GF(q)[x] (q простое).
func pDivMod(a, b []int, q int) (quo, rem []int, err error) {
	A := pTrim(normalizePoly(a, q))
	B := pTrim(normalizePoly(b, q))
	if len(B) == 0 {
		return nil, nil, errors.New("деление на нулевой многочлен")
	}
	invLead, err := modInvInt(B[len(B)-1], q)
	if err != nil {
		return nil, nil, err
	}
	rem = append([]int(nil), A...)
	if len(A) >= len(B) {
		quo = make([]int, len(A)-len(B)+1)
	}
	for len(rem) >= len(B) {
		shift := len(rem) - len(B)
		coef := modQ(rem[len(rem)-1]*invLead, q)
		quo[shift] = coef
		for i := 0; i < len(B); i++ {
			rem[shift+i] = modQ(rem[shift+i]-coef*B[i], q)
		}
		rem = pTrim(rem)
	}
	return pTrim(quo), rem, nil
}

// pExtGCD — расширенный алгоритм Евклида в GF(q)[x]:
// возвращает g = gcd(a,b), s, t: s·a + t·b = g.
func pExtGCD(a, b []int, q int) (g, s, t []int, err error) {
	R0 := pTrim(normalizePoly(a, q))
	R1 := pTrim(normalizePoly(b, q))
	S0, S1 := []int{1}, []int(nil)
	T0, T1 := []int(nil), []int{1}

	for len(R1) > 0 {
		quo, rem, e := pDivMod(R0, R1, q)
		if e != nil {
			return nil, nil, nil, e
		}
		R0, R1 = R1, rem
		NS := pSub(S0, pMul(quo, S1, q), q)
		NT := pSub(T0, pMul(quo, T1, q), q)
		S0, S1 = S1, NS
		T0, T1 = T1, NT
	}
	return R0, S0, T0, nil
}

// InverseModXN возвращает f⁻¹ в Z_q[x]/(x^n − 1).
// Обратный существует ⇔ gcd(f, x^n − 1) — константа в GF(q)[x].
func InverseModXN(f []int, n, q int) ([]int, error) {
	if n <= 0 || q < 2 {
		return nil, errors.New("некорректные n или q")
	}
	modp := make([]int, n+1)
	modp[0] = q - 1 // −1
	modp[n] = 1     // x^n − 1

	g, s, _, err := pExtGCD(f, modp, q)
	if err != nil {
		return nil, err
	}
	if len(g) != 1 {
		return nil, errors.New("f не обратим по модулю x^n−1: gcd(f, x^n−1) не константа")
	}
	invG, err := modInvInt(g[0], q)
	if err != nil {
		return nil, err
	}

	out := make([]int, n)
	for i, c := range s {
		v := modQ(c*invG, q)
		if i < n {
			out[i] = v
		} else {
			// x^i ≡ x^(i mod n) в факторкольце
			out[i%n] = modQ(out[i%n]+v, q)
		}
	}
	return out, nil
}
