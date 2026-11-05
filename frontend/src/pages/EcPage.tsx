import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto'

type CurveParams = {
  p: string
  a: string
  b: string
  gx: string
  gy: string
  n?: string
}

type KeyPair = {
  curve: CurveParams
  priv: string
  pubX: string
  pubY: string
  steps?: Step[]
}

type EncryptResult = {
  c1x: string
  c1y: string
  c2x: string
  c2y: string
  mVal?: string
  steps?: Step[]
}

type DecryptResult = {
  plaintext?: string
  mVal?: string
  steps?: Step[]
}

function StepsList({ steps }: { steps?: Step[] }) {
  if (!steps?.length) return null
  return (
    <div className="steps-block">
      <div className="result-label">Ход решения</div>
      {steps.map((s, i) => (
        <div key={i} className="result">
          <div className="result-label">
            {i + 1}. {s.title}
          </div>
          <div className="mono">{s.detail}</div>
        </div>
      ))}
    </div>
  )
}

function ErrorBox({ message }: { message: string | null }) {
  if (!message) return null
  return <div className="error-box">{message}</div>
}

function Loader({ text }: { text: string }) {
  return (
    <div className="loading-overlay">
      <span className="spinner" />
      {text}
    </div>
  )
}

export default function EcPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('A')
  const [cipher, setCipher] = useState<EncryptResult | null>(null)
  const [dec, setDec] = useState<DecryptResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  async function run(fn: () => Promise<void>) {
    setError(null)
    setLoading(true)
    try {
      await fn()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Ошибка')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="content wide">
      <div className="card">
        <h2>3. Криптосистема на эллиптических кривых</h2>
        <p>
          EC-ElGamal. Backend: <code>POST /api/ec/*</code> → <code>internal/ec</code> (сначала{' '}
          <code>Add</code>, <code>ScalarMul</code>).
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'keys' ? ' active' : ''}`} onClick={() => setTab('keys')}>
          Ключи
        </button>
        <button type="button" className={`tab${tab === 'crypto' ? ' active' : ''}`} onClick={() => setTab('crypto')}>
          Шифрование
        </button>
      </div>

      {tab === 'keys' && (
        <div className="card">
          <h3>Параметры и ключи</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Генерация…" />}
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                const data = await apiPost<KeyPair>('/api/ec/generate', {})
                setKeys(data)
                setCipher(null)
                setDec(null)
              })
            }
          >
            {loading && <span className="spinner" />}
            Сгенерировать
          </button>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 10 }}>
            Реализуй <code>ec.Generate</code> (и при необходимости <code>ScalarMul</code>).
          </p>
          {keys && (
            <>
              <div className="form-row" style={{ marginTop: 14 }}>
                <div className="form-group">
                  <label>p, a, b</label>
                  <input
                    readOnly
                    className="mono"
                    value={`p=${keys.curve.p}, a=${keys.curve.a}, b=${keys.curve.b}`}
                  />
                </div>
                <div className="form-group">
                  <label>G</label>
                  <input readOnly className="mono" value={`(${keys.curve.gx}, ${keys.curve.gy})`} />
                </div>
              </div>
              <div className="form-row">
                <div className="form-group">
                  <label>d (секрет)</label>
                  <input readOnly className="mono" value={keys.priv} />
                </div>
                <div className="form-group">
                  <label>Q = d·G</label>
                  <input readOnly className="mono" value={`(${keys.pubX}, ${keys.pubY})`} />
                </div>
              </div>
              <StepsList steps={keys.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'crypto' && (
        <div className="card">
          <h3>EC-ElGamal</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Запрос к backend…" />}
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте ключи.</p>}
          <div className="form-group">
            <label>Сообщение</label>
            <input value={message} disabled={!keys || loading} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <div className="btn-group">
            <button
              className="btn btn-primary"
              disabled={!keys || loading}
              onClick={() =>
                run(async () => {
                  if (!keys) return
                  const data = await apiPost<EncryptResult>('/api/ec/encrypt', {
                    message,
                    curve: keys.curve,
                    pubX: keys.pubX,
                    pubY: keys.pubY,
                  })
                  setCipher(data)
                  setDec(null)
                })
              }
            >
              {loading && <span className="spinner" />}
              Зашифровать
            </button>
            <button
              className="btn btn-secondary"
              disabled={!keys || !cipher || loading}
              onClick={() =>
                run(async () => {
                  if (!keys || !cipher) return
                  const data = await apiPost<DecryptResult>('/api/ec/decrypt', {
                    c1x: cipher.c1x,
                    c1y: cipher.c1y,
                    c2x: cipher.c2x,
                    c2y: cipher.c2y,
                    curve: keys.curve,
                    priv: keys.priv,
                  })
                  setDec(data)
                })
              }
            >
              Расшифровать
            </button>
          </div>
          {cipher && (
            <>
              <div className="result" style={{ marginTop: 14 }}>
                <div className="result-label">Шифротекст</div>
                <div className="mono">
                  C₁ = ({cipher.c1x}, {cipher.c1y})
                  <br />
                  C₂ = ({cipher.c2x}, {cipher.c2y})
                  {cipher.mVal != null && (
                    <>
                      <br />
                      mVal = {cipher.mVal}
                    </>
                  )}
                </div>
              </div>
              <StepsList steps={cipher.steps} />
            </>
          )}
          {dec && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">Результат</div>
                <div className="mono">
                  {dec.plaintext ?? ''}
                  {dec.mVal != null && `mVal = ${dec.mVal}`}
                </div>
              </div>
              <StepsList steps={dec.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
