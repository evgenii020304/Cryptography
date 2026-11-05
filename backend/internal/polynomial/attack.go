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

// Перебор малого r (−1,0,1)^n и восстановление m = c − r·h.
func attackBruteR(n, q int, h, cipher []int) (*AttackResult, error) {
	if n > 10 {
		return nil, errors.New("для полного перебора r нужно n ≤ 10")
	}
	steps := []Step{
		{Title: "Метод", Detail: "Перебор малого случайного r (коэффициенты −1,0,1) при известном h и c."},
		{Title: "Входные данные атаки", Detail: fmt.Sprintf("h = %s, c = %s (с вкладок генерации и шифрования).", ToString(h), ToString(cipher))},
		{Title: "Идея", Detail: "c = r·h + m ⇒ m = c − r·h. Перебираем r из (−1,0,1)^n."},
	}

	best := ""
	count := 0
	var walk func(pos int, r []int)
	walk = func(pos int, r []int) {
		if count > 20000 {
			return
		}
		if pos == n {
			count++
			rh := Mul(r, h, n, q)
			m := make([]int, n)
			small := true
			for i := 0; i < n; i++ {
				ci := 0
				if i < len(cipher) {
					ci = cipher[i]
				}
				m[i] = modQ(ci-rh[i], q)
				if m[i] > 2 && m[i] < q-2 {
					// не «маленький» коэффициент сообщения
					if m[i] > 5 && m[i] < q-5 {
						small = false
					}
				}
			}
			if small {
				best = ToString(m)
			}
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
		Detail: fmt.Sprintf("Просмотрено до %d кандидатов r. Найден кандидат m с малыми коэффициентами: %s", count, best),
	})
	if best == "" {
		return &AttackResult{
			Method:  "brute_r",
			Details: "явный m не выделен; при больших n перебор неполон",
			Steps:   steps,
		}, nil
	}
	return &AttackResult{
		Method:  "brute_r",
		Secret:  best,
		Details: "восстановлен кандидат сообщения m(x)",
		Steps:   steps,
	}, nil
}

// Линеаризация: представление умножения как системы (демо-описание + простой случай).
func attackLinearization(n, q int, h, cipher []int) (*AttackResult, error) {
	steps := []Step{
		{
			Title: "Метод",
			Detail: "Linearization / линеаризация: мономы секрета объявляют новыми переменными, " +
				"получают (переопределённую) линейную систему.",
		},
		{
			Title: "Применение к схеме",
			Detail: fmt.Sprintf(
				"Уравнение c = r·h + m при фиксированном h даёт связи на коэффициенты r и m. "+
					"n = %d, q = %d. При малой степени и малом q систему можно решать как линейную над Z_q.",
				n, q,
			),
		},
		{
			Title: "Демо-шаг",
			Detail: fmt.Sprintf(
				"Известны h = %s, c = %s. Для полного решения нужна система из многих открытых текстов или структура ключа.",
				ToString(h), ToString(cipher),
			),
		},
		{
			Title:  "Связь с XL",
			Detail: "Атака XL — расширение: уравнения умножают на мономы, пока система не станет линейно разрешимой.",
		},
	}
	return &AttackResult{
		Method:  "linearization",
		Details: "учебный разбор идеи линеаризации; для toy-параметров см. также brute_r",
		Steps:   steps,
	}, nil
}

// Дифференциальная идея: смотрим c(x+Δ) − c(x).
func attackDifferential(n, q int, h []int) (*AttackResult, error) {
	steps := []Step{
		{
			Title:  "Метод",
			Detail: "Differential cryptanalysis: изучают, как разность входа проявляется в разности выхода.",
		},
		{
			Title: "В кольце многочленов",
			Detail: fmt.Sprintf(
				"Если c = r·h + m и m меняется на δ, то Δc = δ (при том же r). "+
					"Статистика Δc при выбранных δ может раскрывать структуру h (здесь h = %s).",
				ToString(h),
			),
		},
		{
			Title:  "Вывод",
			Detail: "На учебных параметрах атака иллюстрирует принцип; на реальных PQ-схемах нужны тысячи пар и тонкий анализ.",
		},
	}
	_ = n
	_ = q
	return &AttackResult{
		Method:  "differential",
		Details: "концептуальная демонстрация дифференциального подхода",
		Steps:   steps,
	}, nil
}
