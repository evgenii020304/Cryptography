import { useState } from 'react'
import { apiPost, apiGet } from '../utils/api'

type Step = { title: string; detail: string }

type NumberResult = {
  p: number
  value: string
  bits: number
  steps?: Step[]
}

type PrimalityResult = {
  p: number
  isPrime: boolean
  method: string
  value?: string
  details?: string
  steps?: Step[]
}

type ListResult = {
  exponents: number[]
  note: string
  steps?: Step[]
}

type Tab = 'compute' | 'lucas' | 'known'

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

export default function MersennePage() {
  const [tab, setTab] = useState<Tab>('compute')
  const [p, setP] = useState(13)
  const [numberRes, setNumberRes] = useState<NumberResult | null>(null)
  const [primeRes, setPrimeRes] = useState<PrimalityResult | null>(null)
  const [listRes, setListRes] = useState<ListResult | null>(null)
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
        <h2>Числа Мерсена</h2>
        <p>
          Число Мерсена: <code>M_p = 2^p − 1</code>. Вычисление, тест Люка–Лемера на
          простоту и список известных показателей. Backend — Go (
          <code>internal/mersenne</code>).
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'compute' ? ' active' : ''}`} onClick={() => setTab('compute')}>
          M_p = 2^p−1
        </button>
        <button type="button" className={`tab${tab === 'lucas' ? ' active' : ''}`} onClick={() => setTab('lucas')}>
          Люка–Лемер
        </button>
        <button type="button" className={`tab${tab === 'known' ? ' active' : ''}`} onClick={() => setTab('known')}>
          Известные p
        </button>
      </div>

      {tab === 'compute' && (
        <div className="card">
          <h3>Вычислить M_p</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Вычисление 2^p − 1…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Показатель p</label>
              <input
                type="number"
                min={2}
                max={4096}
                value={p}
                disabled={loading}
                onChange={(e) => setP(Number(e.target.value))}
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
                    const data = await apiPost<NumberResult>('/api/mersenne/compute', { p })
                    setNumberRes(data)
                  })
                }
              >
                {loading && <span className="spinner" />}
                Вычислить
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            API: <code>POST /api/mersenne/compute</code> → реализовано в{' '}
            <code>mersenne.Compute</code>
          </p>
          {numberRes && (
            <>
              <div className="form-row" style={{ marginTop: 12 }}>
                <div className="form-group">
                  <label>M_p</label>
                  <textarea readOnly className="mono" rows={3} value={numberRes.value} />
                </div>
                <div className="form-group">
                  <label>Бит</label>
                  <input readOnly className="mono" value={String(numberRes.bits)} />
                </div>
              </div>
              <StepsList steps={numberRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'lucas' && (
        <div className="card">
          <h3>Тест Люка–Лемера</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Тест Люка–Лемера…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Показатель p (простое)</label>
              <input
                type="number"
                min={2}
                max={1024}
                value={p}
                disabled={loading}
                onChange={(e) => setP(Number(e.target.value))}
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
                    const data = await apiPost<PrimalityResult>('/api/mersenne/lucas-lehmer', { p })
                    setPrimeRes(data)
                  })
                }
              >
                {loading && <span className="spinner" />}
                Проверить
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            s₀=4, sᵢ₊₁=sᵢ²−2 mod M_p; M_p простое ⇔ sₚ₋₂ ≡ 0. Код:{' '}
            <code>mersenne.LucasLehmer</code>
          </p>
          {primeRes && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">
                  Результат: {primeRes.isPrime ? 'простое' : 'составное / не прошло тест'}
                </div>
                <div className="mono">
                  method = {primeRes.method}
                  {primeRes.details ? `\n${primeRes.details}` : ''}
                  {primeRes.value ? `\nM_p = ${primeRes.value}` : ''}
                </div>
              </div>
              <StepsList steps={primeRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'known' && (
        <div className="card">
          <h3>Известные показатели простых Мерсена</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Загрузка списка…" />}
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                const data = await apiGet<ListResult>('/api/mersenne/known')
                setListRes(data)
              })
            }
          >
            {loading && <span className="spinner" />}
            Загрузить список
          </button>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 10 }}>
            API: <code>GET /api/mersenne/known</code> → <code>mersenne.KnownExponents</code>
          </p>
          {listRes && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">Показатели p</div>
                <div className="mono">{listRes.exponents?.join(', ')}</div>
                {listRes.note && <div style={{ marginTop: 8 }}>{listRes.note}</div>}
              </div>
              <StepsList steps={listRes.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
