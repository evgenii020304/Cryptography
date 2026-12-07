/** Учебный ElGamal на BigInt (малые простые для демо в браузере) */

export type Step = { title: string; detail: string }

export type ElGamalKeys = {
  p: string
  g: string
  x: string
  y: string
  steps: Step[]
}

export type ElGamalCipher = {
  a: string
  b: string
  steps: Step[]
}

function modPow(base: bigint, exp: bigint, mod: bigint): bigint {
  let result = 1n
  base = ((base % mod) + mod) % mod
  while (exp > 0n) {
    if (exp & 1n) result = (result * base) % mod
    base = (base * base) % mod
    exp >>= 1n
  }
  return result
}

function modInv(a: bigint, m: bigint): bigint {
  let [oldR, r] = [((a % m) + m) % m, m]
  let [oldS, s] = [1n, 0n]
  while (r !== 0n) {
    const q = oldR / r
    ;[oldR, r] = [r, oldR - q * r]
    ;[oldS, s] = [s, oldS - q * s]
  }
  if (oldR !== 1n) throw new Error('обратного элемента нет')
  return ((oldS % m) + m) % m
}

function isProbablePrime(n: bigint, k = 8): boolean {
  if (n < 2n) return false
  if (n === 2n || n === 3n) return true
  if (n % 2n === 0n) return false
  let d = n - 1n
  let s = 0n
  while (d % 2n === 0n) {
    d /= 2n
    s++
  }
  const rand = (max: bigint) => {
    const bits = max.toString(2).length
    let x = 0n
    for (let i = 0; i < bits; i++) {
      x = (x << 1n) | BigInt(Math.random() > 0.5 ? 1 : 0)
    }
    return (x % (max - 3n)) + 2n
  }
  for (let i = 0; i < k; i++) {
    const a = rand(n)
    let x = modPow(a, d, n)
    if (x === 1n || x === n - 1n) continue
    let cont = false
    for (let r = 1n; r < s; r++) {
      x = modPow(x, 2n, n)
      if (x === n - 1n) {
        cont = true
        break
      }
    }
    if (cont) continue
    return false
  }
  return true
}

function randomPrime(bits: number): bigint {
  const min = 1n << BigInt(bits - 1)
  const max = (1n << BigInt(bits)) - 1n
  for (let t = 0; t < 5000; t++) {
    let n = 0n
    for (let i = 0; i < bits; i++) {
      n = (n << 1n) | BigInt(Math.random() > 0.5 ? 1 : 0)
    }
    n = min + (n % (max - min + 1n))
    if (n % 2n === 0n) n++
    if (isProbablePrime(n)) return n
  }
  throw new Error('не удалось найти простое')
}

function findGenerator(p: bigint): bigint {
  const phi = p - 1n
  // упрощённо: пробуем малые g
  for (let g = 2n; g < 100n; g++) {
    if (modPow(g, phi / 2n, p) !== 1n) return g
  }
  return 2n
}

export function generate(bits = 32): ElGamalKeys {
  const p = randomPrime(bits)
  const g = findGenerator(p)
  const x = 2n + BigInt(Math.floor(Math.random() * Number(p - 4n)))
  const y = modPow(g, x, p)
  return {
    p: p.toString(),
    g: g.toString(),
    x: x.toString(),
    y: y.toString(),
    steps: [
      { title: 'Простое p', detail: `p = ${p}` },
      { title: 'Генератор g', detail: `g = ${g}` },
      { title: 'Секрет x', detail: `x = ${x}` },
      { title: 'Открытый y', detail: `y = g^x mod p = ${y}` },
    ],
  }
}

export function encrypt(message: string, pStr: string, gStr: string, yStr: string): ElGamalCipher {
  const p = BigInt(pStr)
  const g = BigInt(gStr)
  const y = BigInt(yStr)
  const bytes = new TextEncoder().encode(message)
  let m = 0n
  for (const b of bytes) m = (m << 8n) | BigInt(b)
  if (m >= p) throw new Error('сообщение слишком длинное для p (увеличьте bits)')

  const k = 2n + BigInt(Math.floor(Math.random() * Number(p - 4n)))
  const a = modPow(g, k, p)
  const b = (m * modPow(y, k, p)) % p
  return {
    a: a.toString(),
    b: b.toString(),
    steps: [
      { title: 'Сообщение → m', detail: `m = ${m}` },
      { title: 'Случайный k', detail: `k = ${k}` },
      { title: 'a = g^k mod p', detail: `a = ${a}` },
      { title: 'b = m · y^k mod p', detail: `b = ${b}` },
    ],
  }
}

export function decrypt(aStr: string, bStr: string, pStr: string, xStr: string): { plaintext: string; steps: Step[] } {
  const a = BigInt(aStr)
  const b = BigInt(bStr)
  const p = BigInt(pStr)
  const x = BigInt(xStr)
  const s = modPow(a, x, p)
  const inv = modInv(s, p)
  const m = (b * inv) % p

  // big-endian bytes
  let hex = m.toString(16)
  if (hex.length % 2) hex = '0' + hex
  const bytes = new Uint8Array(hex.length / 2)
  for (let i = 0; i < bytes.length; i++) {
    bytes[i] = parseInt(hex.slice(i * 2, i * 2 + 2), 16)
  }
  const plaintext = new TextDecoder().decode(bytes)
  return {
    plaintext,
    steps: [
      { title: 's = a^x mod p', detail: `s = ${s}` },
      { title: 'm = b · s⁻¹ mod p', detail: `m = ${m}` },
      { title: 'Текст', detail: `plaintext = "${plaintext}"` },
    ],
  }
}
