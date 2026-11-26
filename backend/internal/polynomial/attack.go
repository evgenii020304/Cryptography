package polynomial

import (
	"errors"
	"fmt"
)

// Attack: brute_r | linearization | differential
func Attack(method string, n, q int, h, cipher, f []int, messageHint string) (*AttackResult, error) {
	switch method {
	case "brute_r":
		return attackBruteR(n, q, h, cipher)
	case "linearization":
		return attackLinearization(n, q, h, cipher)
	case "differential":
		return attackDifferential(n, q, h)
	default:
		return nil, errors.New("method: brute_r | linearization | differential")
	}
}

// Перебор малого шума r ∈ {−1,0,1}^n:
// c = r·h + m ⇒ m = c − r·h; истинное r даёт m с коэффициентами 0..2.
func attackBruteR(n, q int, h, cipher []int) (*AttackResult, error) {
	if n > 10 {
		return nil, errors.New("для полного перебора r нужно n ≤ 10: 3^n вариантов. Уменьшите n на вкладке «Ключи»")
	}
	if len(h) != n || len(cipher) != n {
		return nil, errors.New("нужны h и c длины n (сгенерируйте ключи и зашифруйте сообщение)")
	}

	steps := []Step{
		{Title: "Метод", Detail: "Перебор малого r (коэффициенты −1,0,1) при известных h и c."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("h = %s, c = %s.", ToString(h), ToString(cipher))},
		{Title: "Идея", Detail: "c = r·h + m ⇒ m = c − r·h. Истинное r даёт m(x) с коэффициентами только 0,1,2 — это и есть критерий отбора."},
	}

	tried := 0
	var foundM []int
	var foundR []int

	var walk func(pos int, r []int)
	walk = func(pos int, r []int) {
		if foundM != nil {
			return
		}
		if pos == n {
			tried++
			rh := Mul(r, h, n, q)
			m := make([]int, n)
			for i := 0; i < n; i++ {
				mi := modQ(cipher[i]-rh[i], q)
				if mi > 2 {
					return // не коэффициент сообщения
				}
				m[i] = mi
			}
			foundM = m
			foundR = append([]int(nil), r...)
			return
		}
		for _, v := range []int{-1, 0, 1} {
			r[pos] = v
			walk(pos+1, r)
		}
	}
	walk(0, make([]int, n))

	steps = append(steps, Step{
		Title:  "Перебор",
		Detail: fmt.Sprintf("Проверено кандидатов r: %d из 3^%d = %d.", tried, n, pow3(n)),
	})

	if foundM == nil {
		steps = append(steps, Step{
			Title:  "Итог",
			Detail: "НЕ НАЙДЕНО: ни один кандидат r не дал m с коэффициентами только 0, 1, 2. Проверьте, что c получен на этих же h, q, n.",
		})
		return &AttackResult{
			Method:  "brute_r",
			Found:   false,
			Details: "НЕ НАЙДЕНО — сообщение не восстановлено",
			Steps:   steps,
		}, nil
	}

	mInt := digitsToInt(foundM)
	text := string(mInt.Bytes())
	steps = append(steps,
		Step{Title: "Найденный шум", Detail: fmt.Sprintf("r(x) = %s", ToString(foundR))},
		Step{Title: "Восстановленное сообщение", Detail: fmt.Sprintf(
			"m(x) = %s, M = %s, текст = %q. Секрет f не понадобился.",
			ToString(foundM), mInt.String(), text,
		)},
		Step{Title: "Итог", Detail: fmt.Sprintf("НАЙДЕНО: текст %q восстановлен перебором r без знания f.", text)},
	)

	return &AttackResult{
		Method:  "brute_r",
		Found:   true,
		Secret:  fmt.Sprintf("%q", text),
		Details: fmt.Sprintf("НАЙДЕНО — сообщение %q, шум r восстановлен", text),
		Steps:   steps,
	}, nil
}

// Линеаризация: одной пары (h, c) недостаточно — явно фиксируем, что данные не восстановлены.
func attackLinearization(n, q int, h, cipher []int) (*AttackResult, error) {
	steps := []Step{
		{
			Title: "1. Идея метода",
			Detail: "Линеаризация: неизвестные (коэффициенты r и m) и их произведения объявляют " +
				"отдельными переменными, получают линейную систему над Z_q. Если уравнений хватает — решают Гауссом.",
		},
		{
			Title: "2. Что есть на входе",
			Detail: fmt.Sprintf(
				"Одна пара: h = %s, c = %s (n = %d, q = %d).\n"+
					"Уравнение c = r·h + m даёт n соотношений и 2n неизвестных (r и m) — система недоопределена.",
				ToString(h), ToString(cipher), n, q,
			),
		},
		{
			Title: "3. Почему одной пары мало",
			Detail: "Нужны либо много пар (m, c) с одним ключом, либо дополнительные ограничения " +
				"(малость r, как в переборе). Без этого однозначно восстановить m нельзя.",
		},
		{
			Title:  "4. Итог",
			Detail: "НЕ НАЙДЕНО: сообщение и шум не восстановлены. Для учебного восстановления текста используйте «Перебор r».",
		},
	}
	return &AttackResult{
		Method:  "linearization",
		Found:   false,
		Details: "НЕ НАЙДЕНО — одной пары (h, c) недостаточно; данные не восстановлены",
		Steps:   steps,
	}, nil
}

// Дифференциал: без второй пары (другой c при том же r) восстановить сообщение нельзя.
func attackDifferential(n, q int, h []int) (*AttackResult, error) {
	steps := []Step{
		{
			Title:  "1. Идея метода",
			Detail: "Дифференциальный анализ: смотрят, как разность сообщений δ = m₁ − m₂ проявляется в разности шифротекстов Δc.",
		},
		{
			Title: "2. В этой схеме",
			Detail: fmt.Sprintf(
				"При одном и том же шуме r: c₁ = r·h + m₁, c₂ = r·h + m₂ ⇒ Δc = c₁ − c₂ = m₁ − m₂ = δ.\n"+
					"Тогда разность сообщений видна напрямую. Здесь известен только один h = %s (и при наличии — один c).",
				ToString(h),
			),
		},
		{
			Title: "3. Чего не хватает",
			Detail: "Нужна вторая шифровка того же r с другим сообщением (на практике r каждый раз новый — " +
				"атака не срабатывает). Без пары (c₁, c₂) восстановить конкретный текст нельзя.",
		},
		{
			Title:  "4. Итог",
			Detail: "НЕ НАЙДЕНО: секрет и сообщение не восстановлены. Метод показывает принцип, а не взлом текущих данных.",
		},
	}
	_ = n
	_ = q
	return &AttackResult{
		Method:  "differential",
		Found:   false,
		Details: "НЕ НАЙДЕНО — нет второй пары шифротекстов; данные не восстановлены",
		Steps:   steps,
	}, nil
}

func pow3(n int) int {
	r := 1
	for i := 0; i < n; i++ {
		r *= 3
	}
	return r
}
