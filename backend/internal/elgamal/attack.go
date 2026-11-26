package elgamal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"cryptography/internal/number"
)

// Attack маршрутизирует атаки по method: bsgs | rho | nonce
func Attack(method, pStr, gStr, yStr, a1, b1, a2, b2 string) (*AttackResult, error) {
	switch method {
	case "bsgs":
		return attackBSGS(pStr, gStr, yStr)
	case "rho":
		return attackRho(pStr, gStr, yStr)
	case "nonce":
		return attackNonceReuse(pStr, gStr, yStr, a1, b1, a2, b2)
	default:
		return nil, errors.New("method: bsgs | rho | nonce")
	}
}

// Baby-step giant-step: найти x в y = g^x mod p за O(√p).
func attackBSGS(pStr, gStr, yStr string) (*AttackResult, error) {
	p, g, y, err := parsePGY(pStr, gStr, yStr)
	if err != nil {
		return nil, err
	}

	steps := []Step{
		{Title: "Метод", Detail: "Baby-step Giant-step (Шенкс). Поиск x: y ≡ g^x (mod p)."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("Берём открытый ключ с вкладки генерации: p = %s, g = %s, y = %s. Секрет x неизвестен атакующему.", p.String(), g.String(), y.String())},
		{Title: "Идея", Detail: "Пишем x = i·m + j, m = ⌈√(p−1)⌉. Таблица baby-steps g^j, затем giant-steps y·(g^{-m})^i."},
	}

	order := new(big.Int).Sub(p, big.NewInt(1))
	m := new(big.Int).Sqrt(order)
	m.Add(m, big.NewInt(1))

	// baby: map g^j -> j
	table := make(map[string]*big.Int)
	cur := big.NewInt(1)
	one := big.NewInt(1)
	for j := big.NewInt(0); j.Cmp(m) < 0; j.Add(j, one) {
		table[cur.String()] = new(big.Int).Set(j)
		cur = new(big.Int).Mod(new(big.Int).Mul(cur, g), p)
	}
	steps = append(steps, Step{
		Title:  "Baby-steps",
		Detail: fmt.Sprintf("m = ⌈√(p−1)⌉ ≈ %s. Построена таблица из m значений g^j mod p.", m.String()),
	})

	// factor = g^{-m} mod p
	gm := new(big.Int).Exp(g, m, p)
	inv, err := inverseElement(gm, p)
	if err != nil {
		return nil, errors.New("нет обратного к g^m")
	}

	gamma := new(big.Int).Set(y)
	for i := big.NewInt(0); i.Cmp(m) <= 0; i.Add(i, one) {
		if j, ok := table[gamma.String()]; ok {
			// x = i*m + j  (мы используем y * (g^{-m})^i = g^j ⇒ y = g^{i m + j})
			x := new(big.Int).Mul(i, m)
			x.Add(x, j)
			x.Mod(x, order)
			// verify
			check := new(big.Int).Exp(g, x, p)
			if check.Cmp(y) != 0 {
				continue
			}
			steps = append(steps,
				Step{Title: "Совпадение", Detail: fmt.Sprintf("i = %s, j = %s", i.String(), j.String())},
				Step{Title: "Секрет x", Detail: fmt.Sprintf("x = i·m + j = %s. Проверка: g^x ≡ y (mod p).", x.String())},
			)
			return &AttackResult{
				Method:  "bsgs",
				Secret:  x.String(),
				Details: "дискретный логарифм найден методом Шенкса",
				Steps:   steps,
			}, nil
		}
		gamma.Mod(new(big.Int).Mul(gamma, inv), p)
	}

	return nil, errors.New("BSGS: логарифм не найден (увеличьте время или проверьте вход)")
}

// Pollard's Rho для дискретного логарифма (псевдослучайные блуждания).
func attackRho(pStr, gStr, yStr string) (*AttackResult, error) {
	p, g, y, err := parsePGY(pStr, gStr, yStr)
	if err != nil {
		return nil, err
	}
	order := new(big.Int).Sub(p, big.NewInt(1))
	one := big.NewInt(1)

	steps := []Step{
		{Title: "Метод", Detail: "Pollard's Rho для дискретного логарифма — вероятностный алгоритм O(√p) памяти O(1)."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("Открытый ключ: p = %s, g = %s, y = %s.", p.String(), g.String(), y.String())},
		{Title: "Идея", Detail: "Псевдослучайная последовательность состояний X = g^a·y^b; коллизия даёт уравнение на x = log_g y."},
	}

	type state struct{ X, a, b *big.Int }

	// Ветвление по X mod 3: X·g, X², X·y.
	// Точку X = 1 принудительно отправляем в ветку 0: иначе 1² = 1 —
	// неподвижная точка, и блуждание навсегда «залипает» в ней.
	stepFn := func(s state) state {
		ns := state{
			X: new(big.Int).Set(s.X),
			a: new(big.Int).Set(s.a),
			b: new(big.Int).Set(s.b),
		}
		r := new(big.Int).Mod(ns.X, big.NewInt(3)).Int64()
		if ns.X.Cmp(one) == 0 {
			r = 0
		}
		switch r {
		case 0:
			ns.X.Mod(new(big.Int).Mul(ns.X, g), p)
			ns.a.Mod(new(big.Int).Add(ns.a, one), order)
		case 1:
			ns.X.Mod(new(big.Int).Mul(ns.X, ns.X), p)
			ns.a.Mod(new(big.Int).Mul(ns.a, big.NewInt(2)), order)
			ns.b.Mod(new(big.Int).Mul(ns.b, big.NewInt(2)), order)
		default:
			ns.X.Mod(new(big.Int).Mul(ns.X, y), p)
			ns.b.Mod(new(big.Int).Add(ns.b, one), order)
		}
		return ns
	}

	const maxIter = 200000
	const attempts = 16

	for attempt := 0; attempt < attempts; attempt++ {
		// Случайный старт X = g^a0 · y^b0, чтобы не попасть сразу в особые точки.
		a0, err := rand.Int(rand.Reader, order)
		if err != nil {
			return nil, err
		}
		b0, err := rand.Int(rand.Reader, order)
		if err != nil {
			return nil, err
		}
		x0 := new(big.Int).Exp(g, a0, p)
		y0 := new(big.Int).Exp(y, b0, p)
		x0.Mul(x0, y0)
		x0.Mod(x0, p)

		tortoise := state{X: x0, a: new(big.Int).Set(a0), b: new(big.Int).Set(b0)}
		hare := state{X: new(big.Int).Set(x0), a: new(big.Int).Set(a0), b: new(big.Int).Set(b0)}

		for iter := 0; iter < maxIter; iter++ {
			tortoise = stepFn(tortoise)
			hare = stepFn(stepFn(hare))
			if tortoise.X.Cmp(hare.X) != 0 {
				continue
			}
			// g^{a1} y^{b1} = g^{a2} y^{b2} ⇒ (a1−a2) ≡ x·(b2−b1) (mod order)
			aDiff := new(big.Int).Sub(tortoise.a, hare.a)
			aDiff.Mod(aDiff, order)
			bDiff := new(big.Int).Sub(hare.b, tortoise.b)
			bDiff.Mod(bDiff, order)
			if bDiff.Sign() == 0 {
				continue
			}

			x := solveRhoCongruence(p, g, y, order, aDiff, bDiff)
			if x == nil {
				continue
			}
			steps = append(steps,
				Step{Title: "Коллизия", Detail: fmt.Sprintf("найдена на попытке %d, итерация %d", attempt+1, iter+1)},
				Step{Title: "Секрет x", Detail: fmt.Sprintf("x = %s, проверка g^x ≡ y (mod p) OK", x.String())},
			)
			return &AttackResult{
				Method:  "rho",
				Secret:  x.String(),
				Details: "дискретный логарифм найден алгоритмом Pollard's Rho",
				Steps:   steps,
			}, nil
		}
	}

	return nil, errors.New("Pollard's Rho: не сошлось за отведённое число итераций (попробуйте ещё раз или BSGS)")
}

// Повтор k: два шифротекста (a,b1), (a,b2) с одним k ⇒ b1/b2 = m1/m2.
// Если a1==a2, восстанавливаем отношение; при известном одном сообщении — второе.
// Здесь: из a = g^k находим k через BSGS (малый p), затем m = b * y^{-k}.
func attackNonceReuse(pStr, gStr, yStr, a1, b1, a2, b2 string) (*AttackResult, error) {
	p, g, y, err := parsePGY(pStr, gStr, yStr)
	if err != nil {
		return nil, err
	}
	steps := []Step{
		{Title: "Метод", Detail: "Атака на повторное использование k (nonce / ephemeral key)."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("Открытый ключ p,g,y и шифротекст с вкладки «Шифрование»: a = %s, b = %s.", a1, b1)},
		{Title: "Угроза", Detail: "Зная a = g^k, можно найти k (на учебном p — BSGS), затем m = b·(y^k)^{-1} без секрета x."},
	}

	if a1 == "" || b1 == "" {
		return nil, errors.New("нужны a и b хотя бы одного шифротекста; лучше два с одинаковым a")
	}

	_, ok := new(big.Int).SetString(a1, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	B1, ok := new(big.Int).SetString(b1, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга b")
	}

	if a2 != "" && a1 == a2 && b2 != "" {
		B2, _ := new(big.Int).SetString(b2, 10)
		steps = append(steps, Step{
			Title: "Обнаружен одинаковый a",
			Detail: fmt.Sprintf(
				"a₁ = a₂ = %s → один и тот же k. Отношение b₁·b₂⁻¹ ≡ m₁·m₂⁻¹ (mod p).",
				a1,
			),
		})
		if B2 != nil {
			invB2, invErr := inverseElement(B2, p)
			if invErr == nil {
				ratio := new(big.Int).Mod(new(big.Int).Mul(B1, invB2), p)
				steps = append(steps, Step{
					Title:  "Отношение сообщений",
					Detail: fmt.Sprintf("m₁/m₂ ≡ %s (mod p)", ratio.String()),
				})
			}
		}
	}

	// восстановить k = log_g a (BSGS на малом p)
	kRes, err := attackBSGS(pStr, gStr, a1)
	if err != nil {
		return &AttackResult{
			Method:  "nonce",
			Details: "одинаковый a указывает на повтор k; полный разбор k не удался (большой p)",
			Steps:   steps,
		}, nil
	}
	k, _ := new(big.Int).SetString(kRes.Secret, 10)
	steps = append(steps, Step{
		Title:  "Восстановлен k",
		Detail: fmt.Sprintf("k = log_g a = %s (через BSGS на учебной величине p)", k.String()),
	})

	// m = b * (y^k)^{-1} mod p
	yk := new(big.Int).Exp(y, k, p)
	inv, err := inverseElement(yk, p)
	if err != nil {
		return nil, errors.New("нет обратного к y^k")
	}
	m := new(big.Int).Mod(new(big.Int).Mul(B1, inv), p)
	pt := string(m.Bytes())
	steps = append(steps, Step{
		Title:  "Сообщение",
		Detail: fmt.Sprintf("m = b · (y^k)⁻¹ = %s → %q", m.String(), pt),
	})

	_ = g
	return &AttackResult{
		Method:    "nonce",
		Secret:    k.String(),
		Plaintext: pt,
		Details:   "k восстановлен; сообщение расшифровано без секрета x",
		Steps:     steps,
	}, nil
}

// solveRhoCongruence решает сравнение aDiff ≡ x·bDiff (mod order)
// и возвращает проверенный x или nil.
//
// Для order = p−1 (в схеме p = 2q+1) часто gcd(bDiff, order) = 2.
// Тогда из сравнения получаем x mod q, а два возможных подъёма —
// x и x+q — проверяем напрямую по g^x = y. Это дешевле, чем
// тащить CRT для всех делителей order.
func solveRhoCongruence(p, g, y, order, aDiff, bDiff *big.Int) *big.Int {
	one := big.NewInt(1)
	two := big.NewInt(2)
	d := new(big.Int).GCD(nil, nil, bDiff, order)

	var candidates []*big.Int
	switch {
	case d.Cmp(one) == 0:
		inv := new(big.Int).ModInverse(bDiff, order)
		if inv == nil {
			return nil
		}
		candidates = append(candidates, new(big.Int).Mod(new(big.Int).Mul(aDiff, inv), order))

	case d.Cmp(two) == 0 && aDiff.Bit(0) == 0:
		half := new(big.Int).Rsh(order, 1) // q = (p−1)/2
		b2 := new(big.Int).Rsh(bDiff, 1)
		inv := new(big.Int).ModInverse(b2, half)
		if inv == nil {
			return nil
		}
		a2 := new(big.Int).Rsh(aDiff, 1)
		r := new(big.Int).Mod(new(big.Int).Mul(a2, inv), half)
		candidates = append(candidates, r, new(big.Int).Add(r, half))

	default:
		return nil
	}

	for _, x := range candidates {
		if new(big.Int).Exp(g, x, p).Cmp(y) == 0 {
			return x
		}
	}
	return nil
}

func parsePGY(
	pStr,
	gStr,
	yStr string,
) (p, g, y *big.Int, err error) {
	var ok bool

	p, ok = new(big.Int).SetString(pStr, 10)
	if !ok {
		return nil, nil, nil, errors.New("ошибка парсинга p")
	}

	g, ok = new(big.Int).SetString(gStr, 10)
	if !ok {
		return nil, nil, nil, errors.New("ошибка парсинга g")
	}

	y, ok = new(big.Int).SetString(yStr, 10)
	if !ok {
		return nil, nil, nil, errors.New("ошибка парсинга y")
	}

	if p.Cmp(big.NewInt(2)) <= 0 {
		return nil, nil, nil, errors.New(
			"p должно быть больше 2",
		)
	}

	if !number.IsProbablyPrime(p, 32) {
		return nil, nil, nil, errors.New(
			"p должно быть простым числом",
		)
	}

	if g.Cmp(big.NewInt(1)) <= 0 ||
		g.Cmp(p) >= 0 {
		return nil, nil, nil, errors.New(
			"g должно находиться в диапазоне 1 < g < p",
		)
	}

	if y.Sign() <= 0 ||
		y.Cmp(p) >= 0 {
		return nil, nil, nil, errors.New(
			"y должно находиться в диапазоне 1 <= y < p",
		)
	}

	return p, g, y, nil
}

func inverseElement(a, modulus *big.Int) (*big.Int, error) {
	return number.ModInverse(a, modulus)
}
