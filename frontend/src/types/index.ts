export type Step = { title: string; detail: string }

export type RsaKeyPair = {
  n: string
  e: string
  d: string
  p?: string
  q?: string
  phi?: string
  steps?: Step[]
}

export type RsaEncryptResponse = {
  ciphertext: string
  steps?: Step[]
}

export type RsaDecryptResponse = {
  plaintext: string
  steps?: Step[]
}

export type RsaAttackResponse = {
  method: string
  plaintext?: string
  p?: string
  q?: string
  d?: string
  details?: string
  steps?: Step[]
}
