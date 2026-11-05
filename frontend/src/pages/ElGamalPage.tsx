import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto'

type KeyPair = {
  p: string
  g: string
  x: string
  y: string
  steps?: Step[]
}

type EncryptResult = {
  a: string
  b: string
  steps?: Step[]
}

type DecryptResult = {
  plaintext: string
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

export default function ElGamalPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [bits, setBits] = useState(32)
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('Hi')
  const [a, setA] = useState('')
  const [b, setB] = useState('')
  const [encSteps, setEncSteps] = useState<Step[]>()
  const [plain, setPlain] = useState('')
  const [decSteps, setDecSteps] = useState<Step[]>()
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
        <h2>2. Криптосистема Эль-Гамаля</h2>
        <p>
          Дискретный логарифм в Z_p*. Backend: <code>POST /api/elgamal/*</code> →{' '}
          <code>internal/elgamal</code>.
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
          <h3>Генерация ключей</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Генерация ключей…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Размер p (бит)</label>
              <input
                type="number"
                min={16}
                max={256}
                value={bits}
                disabled={loading}
                onChange={(e) => setBits(Number(e.target.value))}
              />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={loading}
                onClick={() =>
                  run(async () => {
                    const data = await apiPost<KeyPair>('/api/elgamal/generate', { bits })
                    setKeys(data)
                    setA('')
                    setB('')
                    setPlain('')
                    setEncSteps(undefined)
                    setDecSteps(undefined)
                  })
                }
              >
                {loading && <span className="spinner" />}
                Сгенерировать
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Реализуй <code>elgamal.Generate</code> — пока API вернёт not implemented.
          </p>
          {keys && (
            <>
              <div className="form-row">
                <div className="form-group">
                  <label>p</label>
                  <input readOnly className="mono" value={keys.p} />
                </div>
                <div className="form-group">
                  <label>g</label>
                  <input readOnly className="mono" value={keys.g} />
                </div>
              </div>
              <div className="form-row">
                <div className="form-group">
                  <label>x (секрет)</label>
                  <input readOnly className="mono" value={keys.x} />
                </div>
                <div className="form-group">
                  <label>y = g^x mod p</label>
                  <input readOnly className="mono" value={keys.y} />
                </div>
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
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте ключи.</p>}
          <div className="form-group">
            <label>Сообщение</label>
            <input value={message} disabled={loading || !keys} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <div className="btn-group">
            <button
              className="btn btn-primary"
              disabled={loading || !keys}
              onClick={() =>
                run(async () => {
                  if (!keys) return
                  const data = await apiPost<EncryptResult>('/api/elgamal/encrypt', {
                    message,
                    p: keys.p,
                    g: keys.g,
                    y: keys.y,
                  })
                  setA(data.a)
                  setB(data.b)
                  setEncSteps(data.steps)
                  setPlain('')
                  setDecSteps(undefined)
                })
              }
            >
              {loading && <span className="spinner" />}
              Зашифровать
            </button>
            <button
              className="btn btn-secondary"
              disabled={loading || !keys || !a}
              onClick={() =>
                run(async () => {
                  if (!keys) return
                  const data = await apiPost<DecryptResult>('/api/elgamal/decrypt', {
                    a,
                    b,
                    p: keys.p,
                    x: keys.x,
                  })
                  setPlain(data.plaintext)
                  setDecSteps(data.steps)
                })
              }
            >
              Расшифровать
            </button>
          </div>
          {a && (
            <div className="form-row" style={{ marginTop: 14 }}>
              <div className="form-group">
                <label>a</label>
                <input readOnly className="mono" value={a} />
              </div>
              <div className="form-group">
                <label>b</label>
                <input readOnly className="mono" value={b} />
              </div>
            </div>
          )}
          <StepsList steps={encSteps} />
          {plain !== '' && (
            <div className="result" style={{ marginTop: 12 }}>
              <div className="result-label">Текст</div>
              <div className="mono">{plain}</div>
            </div>
          )}
          <StepsList steps={decSteps} />
        </div>
      )}
    </div>
  )
}
