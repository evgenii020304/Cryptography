package polynomial

// Операции в кольце Z_q[x]/(x^n − 1):
//   Add — сложение коэффициентов mod q;
//   Mul — циклическая свёртка (x^n ≡ 1);
//   ToString — человекочитаемая запись многочлена.

import "fmt"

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
