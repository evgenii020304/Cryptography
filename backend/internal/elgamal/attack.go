package elgamal

import (
	"errors"
	"fmt"
	"math/big"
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
	inv := new(big.Int).ModInverse(gm, p)
	if inv == nil {
		return nil, errors.New("нет обратного к g^m")
	}

	gamma := new(big.Int).Set(y)
	for i := big.NewInt(0); i.Cmp(m) <= 0; i.Add(i, one) {
		if j, ok := table[gamma.String()]; ok {
			// x = i*m + j  (we used y * (g^{-m})^i = g^j ⇒ y = g^{i m + j})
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

// Упрощённый Pollard's Rho для DLP (метод псевдослучайных блужданий).
func attackRho(pStr, gStr, yStr string) (*AttackResult, error) {
	p, g, y, err := parsePGY(pStr, gStr, yStr)
	if err != nil {
		return nil, err
	}
	order := new(big.Int).Sub(p, big.NewInt(1))

	steps := []Step{
		{Title: "Метод", Detail: "Pollard's Rho для дискретного логарифма — вероятностный алгоритм O(√p) памяти O(1)."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("Открытый ключ: p = %s, g = %s, y = %s.", p.String(), g.String(), y.String())},
		{Title: "Идея", Detail: "Псевдослучайная последовательность в группе; коллизия даёт уравнение на x = log_g y."},
	}

	// f partitions by h mod 3
	// state: X = g^a * y^b
	type state struct{ X, a, b *big.Int }

	stepFn := func(s state) state {
		r := new(big.Int).Mod(s.X, big.NewInt(3)).Int64()
		ns := state{
			X: new(big.Int).Set(s.X),
			a: new(big.Int).Set(s.a),
			b: new(big.Int).Set(s.b),
		}
		switch r {
		case 0:
			ns.X.Mod(new(big.Int).Mul(ns.X, g), p)
			ns.a.Mod(new(big.Int).Add(ns.a, big.NewInt(1)), order)
		case 1:
			ns.X.Mod(new(big.Int).Mul(ns.X, ns.X), p)
			ns.a.Mod(new(big.Int).Mul(ns.a, big.NewInt(2)), order)
			ns.b.Mod(new(big.Int).Mul(ns.b, big.NewInt(2)), order)
		default:
			ns.X.Mod(new(big.Int).Mul(ns.X, y), p)
			ns.b.Mod(new(big.Int).Add(ns.b, big.NewInt(1)), order)
		}
		return ns
	}

	tortoise := state{X: big.NewInt(1), a: big.NewInt(0), b: big.NewInt(0)}
	hare := tortoise
	const maxIter = 2_000_000
	for iter := 0; iter < maxIter; iter++ {
		tortoise = stepFn(tortoise)
		hare = stepFn(stepFn(hare))
		if tortoise.X.Cmp(hare.X) == 0 {
			// g^{a1} y^{b1} = g^{a2} y^{b2} ⇒ g^{a1-a2} = y^{b2-b1} ⇒ (a1-a2) = x (b2-b1) mod order
			aDiff := new(big.Int).Sub(tortoise.a, hare.a)
			aDiff.Mod(aDiff, order)
			bDiff := new(big.Int).Sub(hare.b, tortoise.b)
			bDiff.Mod(bDiff, order)
			if bDiff.Sign() == 0 {
				continue
			}
			// x = aDiff * bDiff^{-1} mod order
			invB := new(big.Int).ModInverse(bDiff, order)
			if invB == nil {
				continue
			}
			x := new(big.Int).Mod(new(big.Int).Mul(aDiff, invB), order)
			if new(big.Int).Exp(g, x, p).Cmp(y) == 0 {
				steps = append(steps,
					Step{Title: "Коллизия", Detail: fmt.Sprintf("найдена на итерации ~%d", iter)},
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
	}
	return nil, errors.New("Pollard's Rho: не сошлось за отведённое число итераций")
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
			invB2 := new(big.Int).ModInverse(B2, p)
			if invB2 != nil {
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
	inv := new(big.Int).ModInverse(yk, p)
	if inv == nil {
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

func parsePGY(pStr, gStr, yStr string) (p, g, y *big.Int, err error) {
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
	return p, g, y, nil
}
