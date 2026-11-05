import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto'

type KeyPair = {
  n: number
  q: number
  f: number[]
  h: number[]
  steps?: Step[]
}

type EncryptResult = {
  cipher: number[]
  steps?: Step[]
}

type DecryptResult = {
  coeffs: number[]
  plaintext?: string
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

export default function PolynomialPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [n, setN] = useState(8)
  const [q, setQ] = useState(67)
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('hi')
  const [cipher, setCipher] = useState<number[] | null>(null)
  const [encSteps, setEncSteps] = useState<Step[]>()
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
        <h2>4. Криптосистема на многочленах</h2>
        <p>
          Кольцо Z_q[x]/(x^n − 1). Backend: <code>POST /api/polynomial/*</code> →{' '}
          <code>internal/polynomial</code>.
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
          <h3>Параметры</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Генерация…" />}
          <div className="form-row">
            <div className="form-group">
              <label>n</label>
              <input type="number" min={2} value={n} disabled={loading} onChange={(e) => setN(Number(e.target.value))} />
            </div>
            <div className="form-group">
              <label>q</label>
              <input type="number" min={3} value={q} disabled={loading} onChange={(e) => setQ(Number(e.target.value))} />
            </div>
          </div>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                const data = await apiPost<KeyPair>('/api/polynomial/generate', { n, q })
                setKeys(data)
                setCipher(null)
                setDec(null)
                setEncSteps(undefined)
              })
            }
          >
            {loading && <span className="spinner" />}
            Сгенерировать
          </button>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 10 }}>
            Реализуй <code>polynomial.Generate</code> (и <code>Add</code>/<code>Mul</code>).
          </p>
          {keys && (
            <>
              <div className="form-row" style={{ marginTop: 14 }}>
                <div className="form-group">
                  <label>n, q</label>
                  <input readOnly className="mono" value={`n=${keys.n}, q=${keys.q}`} />
                </div>
                <div className="form-group">
                  <label>f (секрет)</label>
                  <input readOnly className="mono" value={keys.f?.join(', ')} />
                </div>
              </div>
              <div className="form-group">
                <label>h (открытый)</label>
                <input readOnly className="mono" value={keys.h?.join(', ')} />
              </div>
              <StepsList steps={keys.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'crypto' && (
        <div className="card">
          <h3>Шифрование / расшифрование</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Запрос к backend…" />}
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте параметры.</p>}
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
                  const data = await apiPost<EncryptResult>('/api/polynomial/encrypt', {
                    message,
                    n: keys.n,
                    q: keys.q,
                    h: keys.h,
                  })
                  setCipher(data.cipher)
                  setEncSteps(data.steps)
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
                  const data = await apiPost<DecryptResult>('/api/polynomial/decrypt', {
                    cipher,
                    n: keys.n,
                    q: keys.q,
                    f: keys.f,
                  })
                  setDec(data)
                })
              }
            >
              Расшифровать
            </button>
          </div>
          {cipher && (
            <div className="form-group" style={{ marginTop: 14 }}>
              <label>cipher[]</label>
              <input readOnly className="mono" value={cipher.join(', ')} />
            </div>
          )}
          <StepsList steps={encSteps} />
          {dec && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">Результат</div>
                <div className="mono">
                  {dec.plaintext ?? dec.coeffs?.join(', ')}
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
