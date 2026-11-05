import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }

type PollardResult = {
  n: string
  factor?: string
  cofactor?: string
  b: number
  success: boolean
  details?: string
  steps?: Step[]
}

type PrimalityResult = {
  n: string
  isPrime: boolean
  method: string
  details?: string
  steps?: Step[]
}

type Tab = 'pollard' | 'fermat' | 'pocklington'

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

export default function NMinusOnePage() {
  const [tab, setTab] = useState<Tab>('pollard')
  const [n, setN] = useState('15770708441') // классический пример для p-1 (демо)
  const [b, setB] = useState(100)
  const [a, setA] = useState('2')
  const [factors, setFactors] = useState('2,3,5')
  const [pollardRes, setPollardRes] = useState<PollardResult | null>(null)
  const [fermatRes, setFermatRes] = useState<PrimalityResult | null>(null)
  const [pockRes, setPockRes] = useState<PrimalityResult | null>(null)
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
        <h2>(n−1)-методы</h2>
        <p>
          Метод Полларда <strong>p−1</strong> (факторизация), тест Ферма a^{'{n−1}'} и
          достаточный признак Поклингтона при известном разложении n−1. Backend — Go (
          <code>internal/nminus1</code>).
        </p>
      </div>

      <div className="tabs">
        <button
          type="button"
          className={`tab${tab === 'pollard' ? ' active' : ''}`}
          onClick={() => setTab('pollard')}
        >
          Поллард p−1
        </button>
        <button
          type="button"
          className={`tab${tab === 'fermat' ? ' active' : ''}`}
          onClick={() => setTab('fermat')}
        >
          Тест Ферма
        </button>
        <button
          type="button"
          className={`tab${tab === 'pocklington' ? ' active' : ''}`}
          onClick={() => setTab('pocklington')}
        >
          Поклингтон
        </button>
      </div>

      {tab === 'pollard' && (
        <div className="card">
          <h3>Факторизация: Поллард p−1</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Поллард p−1…" />}
          <div className="form-group">
            <label>n (составное число)</label>
            <input className="mono" value={n} disabled={loading} onChange={(e) => setN(e.target.value)} />
          </div>
          <div className="form-row">
            <div className="form-group">
              <label>Граница гладкости B</label>
              <input
                type="number"
                min={2}
                value={b}
                disabled={loading}
                onChange={(e) => setB(Number(e.target.value))}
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
                    const data = await apiPost<PollardResult>('/api/nminus1/pollard', { n, b })
                    setPollardRes(data)
                  })
                }
              >
                {loading && <span className="spinner" />}
                Запустить
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Если p | n и p−1 B-гладкий: a^M ≡ 1 (mod p) → d = gcd(a^M−1, n). Код:{' '}
            <code>nminus1.PollardPMinus1</code>
          </p>
          {pollardRes && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">
                  {pollardRes.success ? 'Делитель найден' : 'Делитель не найден'}
                </div>
                <div className="mono">
                  B = {pollardRes.b}
                  {pollardRes.factor && (
                    <>
                      <br />
                      factor = {pollardRes.factor}
                      <br />
                      cofactor = {pollardRes.cofactor}
                    </>
                  )}
                  {pollardRes.details && (
                    <>
                      <br />
                      {pollardRes.details}
                    </>
                  )}
                </div>
              </div>
              <StepsList steps={pollardRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'fermat' && (
        <div className="card">
          <h3>Тест Ферма (a^{'{n−1}'} ≡ 1 mod n)</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Тест Ферма…" />}
          <div className="form-group">
            <label>n</label>
            <input className="mono" value={n} disabled={loading} onChange={(e) => setN(e.target.value)} />
          </div>
          <div className="form-row">
            <div className="form-group">
              <label>База a</label>
              <input className="mono" value={a} disabled={loading} onChange={(e) => setA(e.target.value)} />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={loading}
                onClick={() =>
                  run(async () => {
                    const data = await apiPost<PrimalityResult>('/api/nminus1/fermat', { n, a })
                    setFermatRes(data)
                  })
                }
              >
                {loading && <span className="spinner" />}
                Проверить
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Малая теорема Ферма. При ≡ 1 — «вероятно простое» (осторожно с числами
            Кармайкла). Код: <code>nminus1.FermatTest</code>
          </p>
          {fermatRes && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">
                  {fermatRes.isPrime ? 'прошло тест (вероятно простое)' : 'составное'}
                </div>
                <div className="mono">
                  method = {fermatRes.method}
                  {fermatRes.details ? `\n${fermatRes.details}` : ''}
                </div>
              </div>
              <StepsList steps={fermatRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'pocklington' && (
        <div className="card">
          <h3>Признак Поклингтона</h3>
          <ErrorBox message={error} />
          {loading && <Loader text="Поклингтон…" />}
          <div className="form-group">
            <label>n</label>
            <input className="mono" value={n} disabled={loading} onChange={(e) => setN(e.target.value)} />
          </div>
          <div className="form-group">
            <label>Простые делители F | (n−1), через запятую</label>
            <input
              className="mono"
              value={factors}
              disabled={loading}
              onChange={(e) => setFactors(e.target.value)}
              placeholder="2,3,7"
            />
          </div>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                const data = await apiPost<PrimalityResult>('/api/nminus1/pocklington', {
                  n,
                  factors,
                })
                setPockRes(data)
              })
            }
          >
            {loading && <span className="spinner" />}
            Проверить
          </button>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 10 }}>
            Достаточный критерий простоты при F &gt; √n. Код:{' '}
            <code>nminus1.PocklingtonTest</code>
          </p>
          {pockRes && (
            <>
              <div className="result" style={{ marginTop: 12 }}>
                <div className="result-label">
                  {pockRes.isPrime ? 'n простое (по критерию)' : 'не доказано / составное'}
                </div>
                <div className="mono">
                  method = {pockRes.method}
                  {pockRes.details ? `\n${pockRes.details}` : ''}
                </div>
              </div>
              <StepsList steps={pockRes.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
