/** Учебный EC-ElGamal на кривой y² = x³ + ax + b (mod p), малые параметры */

export type Step = { title: string; detail: string }

export type Point = { x: bigint; y: bigint; inf?: boolean }

export type EcKeys = {
  p: string
  a: string
  b: string
  gx: string
  gy: string
  priv: string
  pubX: string
  pubY: string
  steps: Step[]
}

const O: Point = { x: 0n, y: 0n, inf: true }

function mod(n: bigint, p: bigint) {
  return ((n % p) + p) % p
}

function modInv(a: bigint, p: bigint): bigint {
  let [oldR, r] = [mod(a, p), p]
  let [oldS, s] = [1n, 0n]
  while (r !== 0n) {
    const q = oldR / r
    ;[oldR, r] = [r, oldR - q * r]
    ;[oldS, s] = [s, oldS - q * s]
  }
  if (oldR !== 1n) throw new Error('нет обратного')
  return mod(oldS, p)
}

function pointAdd(P: Point, Q: Point, a: bigint, p: bigint): Point {
  if (P.inf) return Q
  if (Q.inf) return P
  if (P.x === Q.x && mod(P.y + Q.y, p) === 0n) return O
  let lam: bigint
  if (P.x === Q.x && P.y === Q.y) {
    if (P.y === 0n) return O
    lam = mod((3n * P.x * P.x + a) * modInv(2n * P.y, p), p)
  } else {
    lam = mod((Q.y - P.y) * modInv(Q.x - P.x, p), p)
  }
  const x = mod(lam * lam - P.x - Q.x, p)
  const y = mod(lam * (P.x - x) - P.y, p)
  return { x, y }
}

function scalarMul(k: bigint, P: Point, a: bigint, p: bigint): Point {
  let R = O
  let Q = P
  let e = k
  while (e > 0n) {
    if (e & 1n) R = pointAdd(R, Q, a, p)
    Q = pointAdd(Q, Q, a, p)
    e >>= 1n
  }
  return R
}

/** Фиксированная учебная кривая: y² = x³ + 2x + 2 mod 17, G = (5,1) */
export function generate(): EcKeys {
  const p = 17n
  const a = 2n
  const b = 2n
  const G: Point = { x: 5n, y: 1n }
  const priv = BigInt(2 + Math.floor(Math.random() * 14))
  const Pub = scalarMul(priv, G, a, p)
  if (Pub.inf) throw new Error('неудачная генерация')
  return {
    p: p.toString(),
    a: a.toString(),
    b: b.toString(),
    gx: G.x.toString(),
    gy: G.y.toString(),
    priv: priv.toString(),
    pubX: Pub.x.toString(),
    pubY: Pub.y.toString(),
    steps: [
      { title: 'Кривая', detail: `y² = x³ + ${a}x + ${b} (mod ${p})` },
      { title: 'Базовая точка G', detail: `G = (${G.x}, ${G.y})` },
      { title: 'Секрет d', detail: `d = ${priv}` },
      { title: 'Открытый ключ Q', detail: `Q = d·G = (${Pub.x}, ${Pub.y})` },
    ],
  }
}

/** Шифруем маленький integer-message как точку: m·G (учебный вариант) */
export function encrypt(
  message: string,
  pStr: string,
  aStr: string,
  gx: string,
  gy: string,
  pubX: string,
  pubY: string,
): { c1x: string; c1y: string; c2x: string; c2y: string; mVal: string; steps: Step[] } {
  const p = BigInt(pStr)
  const a = BigInt(aStr)
  const G: Point = { x: BigInt(gx), y: BigInt(gy) }
  const Q: Point = { x: BigInt(pubX), y: BigInt(pubY) }

  // сообщение → число 1..10 для toy-кривой
  let mVal = 0n
  for (const c of message) mVal += BigInt(c.charCodeAt(0))
  mVal = (mVal % 10n) + 1n

  const k = BigInt(2 + Math.floor(Math.random() * 12))
  const C1 = scalarMul(k, G, a, p)
  const M = scalarMul(mVal, G, a, p)
  const kQ = scalarMul(k, Q, a, p)
  const C2 = pointAdd(M, kQ, a, p)
  if (C1.inf || C2.inf) throw new Error('точка на бесконечности')

  return {
    c1x: C1.x.toString(),
    c1y: C1.y.toString(),
    c2x: C2.x.toString(),
    c2y: C2.y.toString(),
    mVal: mVal.toString(),
    steps: [
      { title: 'Код сообщения', detail: `m = ${mVal} (сжатое представление текста для toy-кривой)` },
      { title: 'Точка M = m·G', detail: `M = (${M.x}, ${M.y})` },
      { title: 'Случайный k', detail: `k = ${k}` },
      { title: 'C₁ = k·G', detail: `C₁ = (${C1.x}, ${C1.y})` },
      { title: 'C₂ = M + k·Q', detail: `C₂ = (${C2.x}, ${C2.y})` },
    ],
  }
}

export function decrypt(
  c1x: string,
  c1y: string,
  c2x: string,
  c2y: string,
  pStr: string,
  aStr: string,
  gx: string,
  gy: string,
  priv: string,
): { mVal: string; steps: Step[] } {
  const p = BigInt(pStr)
  const a = BigInt(aStr)
  const d = BigInt(priv)
  const G: Point = { x: BigInt(gx), y: BigInt(gy) }
  const C1: Point = { x: BigInt(c1x), y: BigInt(c1y) }
  const C2: Point = { x: BigInt(c2x), y: BigInt(c2y) }

  const dC1 = scalarMul(d, C1, a, p)
  const neg: Point = { x: dC1.x, y: mod(-dC1.y, p) }
  const M = pointAdd(C2, neg, a, p)

  // brute m in 1..15
  let found = 0n
  for (let m = 1n; m <= 15n; m++) {
    const cand = scalarMul(m, G, a, p)
    if (!cand.inf && cand.x === M.x && cand.y === M.y) {
      found = m
      break
    }
  }

  return {
    mVal: found.toString(),
    steps: [
      { title: 'd·C₁', detail: `d·C₁ = (${dC1.x}, ${dC1.y})` },
      { title: 'M = C₂ − d·C₁', detail: `M = (${M.x}, ${M.y})` },
      { title: 'Восстановление m', detail: found ? `m = ${found}` : 'не найдено' },
    ],
  }
}
