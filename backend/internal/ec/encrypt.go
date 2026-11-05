package ec

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

// Encrypt — EC-ElGamal на точке.
//
// Сообщение для toy-кривой сжимается в целое m ∈ 1..10, затем M = m·G.
//
//	C1 = k·G
//	C2 = M + k·Q
//
// Получатель восстановит M = C2 − d·C1.
func Encrypt(message string, curve CurveParams, pubX, pubY string) (*EncryptResult, error) {
	if message == "" {
		return nil, errors.New("пустое сообщение")
	}
	p, ok := new(big.Int).SetString(curve.P, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	a, ok := new(big.Int).SetString(curve.A, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	G := &biPoint{x: mustBI(curve.Gx), y: mustBI(curve.Gy)}
	Q := &biPoint{x: mustBI(pubX), y: mustBI(pubY)}

	// кодирование текста в малый m (ограничение учебной кривой)
	var sum int
	for _, c := range message {
		sum += int(c)
	}
	mVal := int64(sum%10) + 1
	mBI := big.NewInt(mVal)

	M, err := scalarMulBI(p, a, mBI, G)
	if err != nil {
		return nil, err
	}

	k, err := rand.Int(rand.Reader, big.NewInt(15))
	if err != nil {
		return nil, err
	}
	k.Add(k, big.NewInt(1))

	C1, err := scalarMulBI(p, a, k, G)
	if err != nil {
		return nil, err
	}
	kQ, err := scalarMulBI(p, a, k, Q)
	if err != nil {
		return nil, err
	}
	C2, err := addBI(p, a, M, kQ)
	if err != nil {
		return nil, err
	}
	if C1.inf || C2.inf {
		return nil, errors.New("получилась точка на бесконечности")
	}

	return &EncryptResult{
		C1X: C1.x.String(), C1Y: C1.y.String(),
		C2X: C2.x.String(), C2Y: C2.y.String(),
		MVal: mBI.String(),
		Steps: []Step{
			{
				Title: "Кодирование сообщения в точку",
				Detail: fmt.Sprintf(
					"Текст %q сжимаем в целое m = %s (mod 10 + 1) — только для демонстрации на малой кривой. "+
						"Точка сообщения: M = m·G = %s.",
					message, mBI.String(), fmtPoint(M),
				),
			},
			{
				Title: "Сеансовый скаляр k",
				Detail: fmt.Sprintf(
					"Случайный k = %s (аналог k в классическом Эль-Гамале). Для каждого сообщения — новый k.",
					k.String(),
				),
			},
			{
				Title: "C₁ = k · G",
				Detail: fmt.Sprintf(
					"C₁ = %s. Это «публичная» часть сеанса: получатель умножит C₁ на свой секрет d.",
					fmtPoint(C1),
				),
			},
			{
				Title: "C₂ = M + k · Q",
				Detail: fmt.Sprintf(
					"k·Q = k·(d·G) = d·(k·G) = d·C₁. Поэтому C₂ = M + d·C₁ = %s. "+
						"Шифротекст — пара точек (C₁, C₂).",
					fmtPoint(C2),
				),
			},
		},
	}, nil
}

// Decrypt восстанавливает M = C2 − d·C1 и ищет m перебором m·G.
func Decrypt(c1x, c1y, c2x, c2y string, curve CurveParams, priv string) (*DecryptResult, error) {
	p, ok := new(big.Int).SetString(curve.P, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга p")
	}
	a, ok := new(big.Int).SetString(curve.A, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга a")
	}
	d, ok := new(big.Int).SetString(priv, 10)
	if !ok {
		return nil, errors.New("ошибка парсинга d")
	}
	G := &biPoint{x: mustBI(curve.Gx), y: mustBI(curve.Gy)}
	C1 := &biPoint{x: mustBI(c1x), y: mustBI(c1y)}
	C2 := &biPoint{x: mustBI(c2x), y: mustBI(c2y)}

	dC1, err := scalarMulBI(p, a, d, C1)
	if err != nil {
		return nil, err
	}
	// M = C2 + (−d·C1)
	M, err := addBI(p, a, C2, negBI(p, dC1))
	if err != nil {
		return nil, err
	}

	var found int64
	for m := int64(1); m <= 15; m++ {
		cand, err := scalarMulBI(p, a, big.NewInt(m), G)
		if err != nil || cand.inf || M.inf {
			continue
		}
		if cand.x.Cmp(M.x) == 0 && cand.y.Cmp(M.y) == 0 {
			found = m
			break
		}
	}

	steps := []Step{
		{
			Title: "Вычисление d · C₁",
			Detail: fmt.Sprintf(
				"d·C₁ = d·(k·G) = k·(d·G) = k·Q = %s — та же маска, что при шифровании.",
				fmtPoint(dC1),
			),
		},
		{
			Title: "Снятие маски M = C₂ − d·C₁",
			Detail: fmt.Sprintf(
				"C₂ = M + k·Q, поэтому M = C₂ − d·C₁ = %s.",
				fmtPoint(M),
			),
		},
	}
	if found == 0 {
		steps = append(steps, Step{
			Title:  "Декодирование m",
			Detail: "Перебор m·G для m = 1..15 не нашёл совпадения с M.",
		})
		return &DecryptResult{Steps: steps}, errors.New("не удалось восстановить m")
	}
	steps = append(steps, Step{
		Title: "Декодирование m",
		Detail: fmt.Sprintf(
			"Ищем m, для которого m·G = M. Найдено m = %d (учебный перебор; в реальных схемах используют обратимое кодирование в точку).",
			found,
		),
	})

	return &DecryptResult{
		MVal:  fmt.Sprintf("%d", found),
		Steps: steps,
	}, nil
}

func mustBI(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return big.NewInt(0)
	}
	return v
}
