package polynomial

// Add — сложение многочленов по коэффициентам mod q.
//
// TODO: r[i] = (a[i] + b[i]) mod q, выровнять длины.
func Add(a, b []int, q int) []int {
	// TODO
	return nil
}

// Mul — умножение в кольце Z_q[x]/(x^n − 1)
// (свёртка с приведением степени mod n).
//
// TODO:
//
//	r[(i+j) mod n] += a[i]*b[j] (mod q)
func Mul(a, b []int, n, q int) []int {
	// TODO
	return nil
}

// ToString — человекочитаемый вид "3 + 2x + x^2".
//
// TODO: обойти коэффициенты, собрать строку.
func ToString(p []int) string {
	// TODO
	return ""
}
