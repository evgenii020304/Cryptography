/** Учебная схема: сообщение как многочлен, ключ — многочлен, операции mod (x^n − 1) и mod q */

export type Step = { title: string; detail: string }

export type PolyKeys = {
  n: number
  q: number
  f: number[] // секрет
  h: number[] // открытый ≈ g/f mod q
  steps: Step[]
}

function trim(p: number[]) {
  while (p.length > 1 && p[p.length - 1] === 0) p.pop()
  return p
}

function polyAdd(a: number[], b: number[], q: number) {
  const n = Math.max(a.length, b.length)
  const r = Array(n).fill(0)
  for (let i = 0; i < n; i++) {
    r[i] = ((a[i] ?? 0) + (b[i] ?? 0)) % q
    if (r[i] < 0) r[i] += q
  }
  return trim(r)
}

function polyMul(a: number[], b: number[], n: number, q: number) {
  const r = Array(n).fill(0)
  for (let i = 0; i < a.length; i++) {
    for (let j = 0; j < b.length; j++) {
      const k = (i + j) % n
      r[k] = (r[k] + a[i] * b[j]) % q
      if (r[k] < 0) r[k] += q
    }
  }
  return r
}

function polyToStr(p: number[]) {
  if (!p.length) return '0'
  return p
    .map((c, i) => {
      if (c === 0) return null
      if (i === 0) return `${c}`
      if (i === 1) return c === 1 ? 'x' : c === -1 ? '-x' : `${c}x`
      return c === 1 ? `x^${i}` : c === -1 ? `-x^${i}` : `${c}x^${i}`
    })
    .filter(Boolean)
    .join(' + ')
    .replace(/\+ -/g, '- ') || '0'
}

function randSmall(n: number, bound: number) {
  return Array.from({ length: n }, () => Math.floor(Math.random() * (2 * bound + 1)) - bound)
}

export function generate(n = 8, q = 67): PolyKeys {
  const f = randSmall(n, 1)
  f[0] = f[0] === 0 ? 1 : f[0]
  const g = randSmall(n, 1)
  // упрощённо: h = g (демо без инверсии f) — помечаем как учебную модель
  const h = g.map((x) => ((x % q) + q) % q)
  return {
    n,
    q,
    f,
    h,
    steps: [
      { title: 'Параметры', detail: `кольцо R = Z_q[x]/(x^n − 1), n = ${n}, q = ${q}` },
      { title: 'Секретный f', detail: `f(x) = ${polyToStr(f)}` },
      { title: 'Многочлен g', detail: `g(x) = ${polyToStr(g)}` },
      {
        title: 'Открытый h',
        detail: `h(x) ≈ g (учебная упрощённая модель) = ${polyToStr(h)}`,
      },
    ],
  }
}

export function encrypt(
  message: string,
  n: number,
  q: number,
  h: number[],
): { cipher: number[]; steps: Step[] } {
  const m = Array(n).fill(0)
  for (let i = 0; i < Math.min(message.length, n); i++) {
    m[i] = message.charCodeAt(i) % 3 // малые коэффициенты
  }
  const r = randSmall(n, 1)
  const rh = polyMul(r, h, n, q)
  const c = polyAdd(rh, m, q)
  return {
    cipher: c,
    steps: [
      { title: 'Сообщение → m(x)', detail: `m = ${polyToStr(m)}` },
      { title: 'Случайный r(x)', detail: `r = ${polyToStr(r)}` },
      { title: 'c = r·h + m', detail: `c(x) = ${polyToStr(c)}` },
    ],
  }
}

export function decrypt(
  cipher: number[],
  n: number,
  q: number,
  f: number[],
): { coeffs: number[]; approx: string; steps: Step[] } {
  // учебное: «расшифровка» через f·c с приведением к малым коэффициентам
  const fc = polyMul(f, cipher, n, q)
  const centered = fc.map((x) => {
    let v = x % q
    if (v > q / 2) v -= q
    return v
  })
  const chars = centered
    .map((v) => {
      const c = Math.abs(v) % 128
      return c >= 32 && c < 127 ? String.fromCharCode(c) : ''
    })
    .join('')
  return {
    coeffs: centered,
    approx: chars || polyToStr(centered),
    steps: [
      { title: 'a = f·c mod q', detail: `a = ${polyToStr(fc)}` },
      { title: 'Центрирование', detail: `коэффициенты ≈ ${centered.join(', ')}` },
      { title: 'Результат (демо)', detail: approx || polyToStr(centered) },
    ],
  }
}

export { polyToStr }
