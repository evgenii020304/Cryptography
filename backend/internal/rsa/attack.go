package rsa

import (
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// AttackFactor — факторизация n: пробное деление малыми простыми,
// затем ρ-алгоритм Полларда. Работает для учебных ключей до ~80 бит.
func AttackFactor(nStr, eStr, ciphertext string) (*AttackResult, error) {
	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok || n.Sign() <= 0 {
		return nil, errors.New("ошибка парсинга n")
	}
	e, ok := new(big.Int).SetString(eStr, 10)
	if !ok || e.Sign() <= 0 {
		return nil, errors.New("ошибка парсинга e")
	}
	if n.BitLen() > 80 {
		return nil, errors.New("n больше 80 бит — для учебной атаки сгенерируйте ключи поменьше (32–64 бита)")
	}
	if number.IsProbablyPrime(n, 24) {
		return nil, errors.New("n простое — это не RSA-модуль")
	}

	steps := []Step{
		{Title: "Метод", Detail: "Пробное деление малыми простыми + факторизация Полларда ρ"},
		{Title: "Цель", Detail: "Найти нетривиальный делитель p числа n и восстановить секретный ключ"},
	}

	for _, sp := range []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
		d := big.NewInt(sp)
		if new(big.Int).Mod(n, d).Sign() == 0 {
			steps = append(steps, Step{Title: "Пробное деление", Detail: fmt.Sprintf("n делится на %d", sp)})
			return finishFactor(n, e, d, ciphertext, steps)
		}
	}

	steps = append(steps, Step{
		Title:  "Пробное деление",
		Detail: "Делителей до 37 нет — переходим к ρ-алгоритму Полларда (сложность ≈ O(n^{1/4})).",
	})

	p := pollardRhoFactor(n)
	if p == nil || p.Cmp(big.NewInt(1)) == 0 || p.Cmp(n) == 0 {
		return nil, errors.New("ρ-алгоритм не нашёл делитель; попробуйте метод Ферма или ключи поменьше")
	}
	steps = append(steps, Step{Title: "ρ-алгоритм Полларда", Detail: fmt.Sprintf("найден делитель p = %s", p.String())})
	return finishFactor(n, e, p, ciphertext, steps)
}

func pollardRhoFactor(n *big.Int) *big.Int {
	if n.Bit(0) == 0 {
		return big.NewInt(2)
	}
	one := big.NewInt(1)
	two := big.NewInt(2)

	for c := int64(1); c <= 32; c++ {
		cc := big.NewInt(c)
		f := func(x *big.Int) *big.Int {
			z := new(big.Int).Mul(x, x)
			z.Add(z, cc)
			z.Mod(z, n)
			return z
		}
		x := new(big.Int).Set(two)
		y := new(big.Int).Set(two)
		d := big.NewInt(1)

		for i := 0; i < 1_000_000 && d.Cmp(one) == 0; i++ {
			x = f(x)
			y = f(f(y))
			diff := new(big.Int).Sub(x, y)
			diff.Abs(diff)
			g := number.GCD(diff, n)
			d.Set(g)
		}
		if d.Cmp(one) != 0 && d.Cmp(n) != 0 {
			return d
		}
	}
	return nil
}

// AttackFermat — метод Ферма (эффективен при p ≈ q).
func AttackFermat(nStr, eStr, ciphertext string) (*AttackResult, error) {
	n, ok := new(big.Int).SetString(nStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга n")
	}
	if n.Sign() <= 0 {
		return nil, errors.New("n должно быть положительным")
	}
	if number.IsProbablyPrime(n, 24) {
		return nil, errors.New("n простое — это не RSA-модуль")
	}
	e, ok := new(big.Int).SetString(eStr, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга e")
	}

	steps := []Step{
		{Title: "Метод", Detail: "Факторизация методом Ферма"},
		{Title: "Идея", Detail: "Если p ≈ q, то n = a² − b² = (a−b)(a+b). Ищем a ≥ ⌈√n⌉, пока a² − n не станет полным квадратом."},
	}

	a := new(big.Int).Sqrt(n)
	if new(big.Int).Mul(a, a).Cmp(n) < 0 {
		a.Add(a, big.NewInt(1))
	}

	maxIter := 1_000_000
	for i := 0; i < maxIter; i++ {
		b2 := new(big.Int).Sub(new(big.Int).Mul(a, a), n)
		if b2.Sign() < 0 {
			a.Add(a, big.NewInt(1))
			continue
		}
		b := new(big.Int).Sqrt(b2)
		if new(big.Int).Mul(b, b).Cmp(b2) == 0 {
			p := new(big.Int).Sub(a, b)
			q := new(big.Int).Add(a, b)
			if p.Cmp(big.NewInt(1)) <= 0 || q.Cmp(big.NewInt(1)) <= 0 ||
				p.Cmp(n) >= 0 || q.Cmp(n) >= 0 {
				a.Add(a, big.NewInt(1))
				continue
			}
			steps = append(steps,
				Step{Title: "Найдено a, b", Detail: fmt.Sprintf("a = %s, b = %s (итераций: %d)", a.String(), b.String(), i+1)},
				Step{Title: "Делители", Detail: fmt.Sprintf("p = a−b = %s\nq = a+b = %s", p.String(), q.String())},
			)
			return finishFactor(n, e, p, ciphertext, steps)
		}
		a.Add(a, big.NewInt(1))
	}

	return nil, errors.New("метод Ферма: не найдено за отведённое число итераций (p и q слишком далеки)")
}

// AttackHastad — атака Хостада (broadcast attack) через Китайскую теорему об остатках.
//
// Условие: одно и то же сообщение m зашифровано с одинаковым малым e
// под разными попарно взаимно простыми модулями n₁, …, nₑ:
//
//	cᵢ ≡ m^e (mod nᵢ)
//
// Если m^e < ∏ nᵢ, то по CRT восстанавливается точное значение x = m^e,
// после чего m = ∛x (или корень степени e).
//
// Классический учебный случай: e = 3 и три шифротекста.
func AttackHastad(eStr string, moduliStr, ciphertextsStr []string) (*AttackResult, error) {
	if len(moduliStr) == 0 || len(moduliStr) != len(ciphertextsStr) {
		return nil, errors.New("нужно передать одинаковое число модулей и шифротекстов")
	}

	e, ok := new(big.Int).SetString(eStr, 10)
	if !ok || e.Sign() <= 0 {
		return nil, errors.New("ошибка парсинга e")
	}
	if !e.IsInt64() || e.Int64() < 2 {
		return nil, errors.New("e должно быть небольшим целым ≥ 2")
	}
	exp := e.Int64()

	if int64(len(moduliStr)) < exp {
		return nil, fmt.Errorf("для e = %d нужно минимум %d пар (nᵢ, cᵢ), получено %d", exp, exp, len(moduliStr))
	}

	// Берём ровно e пар (достаточно для атаки).
	k := int(exp)
	moduli := make([]*big.Int, k)
	remainders := make([]*big.Int, k)

	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Атака Хостада (Håstad broadcast attack) с использованием Китайской теоремы об остатках",
		},
		{
			Title: "Условие атаки",
			Detail: fmt.Sprintf(
				"Одно сообщение m зашифровано с одинаковым малым e = %s под разными модулями:\n"+
					"cᵢ ≡ m^e (mod nᵢ), i = 1…%d\n"+
					"Модули попарно взаимно просты, и m^e < ∏ nᵢ.",
				e.String(), k,
			),
		},
	}

	for i := 0; i < k; i++ {
		n, ok := new(big.Int).SetString(moduliStr[i], 10)
		if !ok || n.Sign() <= 0 {
			return nil, fmt.Errorf("ошибка парсинга n[%d]", i)
		}
		c, ok := new(big.Int).SetString(ciphertextsStr[i], 10)
		if !ok || c.Sign() < 0 {
			return nil, fmt.Errorf("ошибка парсинга c[%d]", i)
		}
		if c.Cmp(n) >= 0 {
			return nil, fmt.Errorf("c[%d] должно быть < n[%d]", i, i)
		}
		moduli[i] = n
		remainders[i] = c
		steps = append(steps, Step{
			Title:  fmt.Sprintf("Входные данные [%d]", i+1),
			Detail: fmt.Sprintf("n = %s\nc = %s", n.String(), c.String()),
		})
	}

	// CRT: находим x такое, что x ≡ cᵢ (mod nᵢ) и 0 ≤ x < ∏ nᵢ.
	// При выполнении условия атаки x = m^e (без взятия по модулю).
	x, err := number.CRT(remainders, moduli)
	if err != nil {
		return nil, fmt.Errorf("CRT: %w", err)
	}

	prod := big.NewInt(1)
	for _, n := range moduli {
		prod.Mul(prod, n)
	}

	steps = append(steps, Step{
		Title: "Китайская теорема об остатках",
		Detail: fmt.Sprintf(
			"Решаем систему:\n  x ≡ cᵢ (mod nᵢ), i = 1…%d\n"+
				"Получаем единственное x в диапазоне 0 ≤ x < N, где N = ∏ nᵢ =\n%s\n\n"+
				"x = %s\n\n"+
				"При m^e < N это значение равно m^e в целых числах (без модуля).",
			k, prod.String(), x.String(),
		),
	})

	// Извлекаем корень степени e.
	m := intRoot(x, exp)
	if m == nil {
		return nil, errors.New("не удалось извлечь корень степени e")
	}

	check := new(big.Int).Exp(m, e, nil)
	if check.Cmp(x) != 0 {
		steps = append(steps, Step{
			Title:  "Проверка",
			Detail: "m^e ≠ x — условие m^e < ∏ nᵢ, скорее всего, не выполнено, либо данные некорректны",
		})
		return nil, errors.New("атака неприменима: m^e ≥ ∏ nᵢ или данные не соответствуют одной и той же открытой строке")
	}

	plaintext := string(m.Bytes())
	steps = append(steps,
		Step{
			Title: "Извлечение корня",
			Detail: fmt.Sprintf(
				"Вычисляем m = x^(1/%s) = %s\nПроверка: m^e = %s = x — верно.",
				e.String(), m.String(), check.String(),
			),
		},
		Step{
			Title:  "Восстановленный текст",
			Detail: fmt.Sprintf("Байты числа m интерпретируем как строку: %q", plaintext),
		},
	)

	return &AttackResult{
		Method:    "hastad",
		Plaintext: plaintext,
		Details:   "сообщение восстановлено по Китайской теореме об остатках (атака Хостада)",
		Steps:     steps,
	}, nil
}

func finishFactor(n, e, p *big.Int, ciphertext string, steps []Step) (*AttackResult, error) {
	if p == nil || p.Cmp(big.NewInt(1)) <= 0 || p.Cmp(n) >= 0 {
		return nil, errors.New("найден некорректный делитель")
	}
	if new(big.Int).Mod(n, p).Sign() != 0 {
		return nil, errors.New("найденное число не является делителем n")
	}

	q := new(big.Int).Div(n, p)
	one := big.NewInt(1)
	phi := new(big.Int).Mul(new(big.Int).Sub(p, one), new(big.Int).Sub(q, one))
	g, x, _ := number.ExtendedGCD(e, phi)

	if g.Cmp(big.NewInt(1)) != 0 {
		return nil, errors.New("не удалось восстановить d: e и φ(n) не взаимно просты")
	}

	d := new(big.Int).Mod(x, phi)

	steps = append(steps,
		Step{Title: "q = n / p", Detail: q.String()},
		Step{Title: "φ(n) = (p−1)(q−1)", Detail: phi.String()},
		Step{Title: "d = e⁻¹ mod φ(n)", Detail: d.String()},
	)

	result := &AttackResult{
		Method:  "factor",
		P:       p.String(),
		Q:       q.String(),
		D:       d.String(),
		Details: "ключ восстановлен через факторизацию",
		Steps:   steps,
	}

	if ciphertext != "" {
		c, ok := new(big.Int).SetString(ciphertext, 10)
		if ok {
			m := number.PowMod(c, d, n)
			result.Plaintext = string(m.Bytes())
			result.Steps = append(result.Steps, Step{
				Title:  "Расшифровка",
				Detail: fmt.Sprintf("plaintext = %q", result.Plaintext),
			})
		}
	}

	return result, nil
}

// intRoot — целочисленный корень степени exp из x (бинарный поиск).
func intRoot(x *big.Int, exp int64) *big.Int {
	if x.Sign() < 0 {
		return nil
	}
	if x.Sign() == 0 {
		return big.NewInt(0)
	}

	low := big.NewInt(1)
	high := new(big.Int).Set(x)
	e := big.NewInt(exp)

	for low.Cmp(high) <= 0 {
		mid := new(big.Int).Rsh(new(big.Int).Add(low, high), 1)
		pow := new(big.Int).Exp(mid, e, nil)
		cmp := pow.Cmp(x)
		if cmp == 0 {
			return mid
		}
		if cmp < 0 {
			low.Add(mid, big.NewInt(1))
		} else {
			high.Sub(mid, big.NewInt(1))
		}
	}
	return high
}
