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
type PrimalityResult = { n: string; isPrime: boolean; method: string; details?: string; steps?: Step[] }
type Tab = 'pollard' | 'fermat' | 'pocklington'

function StepsList({ steps }: { steps?: Step[] }) {
  if (!steps?.length) return null
  return (
    <div className="island">
      <div className="island-title">Ход решения</div>
      {steps.map((s, i) => (
        <div key={i} className="result">
          <div className="result-label">{i + 1}. {s.title}</div>
          <div className="mono">{s.detail}</div>
        </div>
      ))}
    </div>
  )
}

function ErrorIsland({ message }: { message: string | null }) {
  if (!message) return null
  return (
    <div className="island error-island">
      <div className="island-title">Ошибка</div>
      <div>{message}</div>
    </div>
  )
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
  // Пример Полларда: n = 15770708441 = 135979 · 116053 (p−1 гладкая)
  const [n, setN] = useState('15770708441')
  const [b, setB] = useState(100)
  const [a, setA] = useState('2')
  // Поклингтон: n = 31, n−1 = 30 = 2·3·5, F = 30 > √31
  const [factors, setFactors] = useState('2,3,5')
  const [pockN, setPockN] = useState('31')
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
          Методы, связанные со структурой n−1. Поллард p−1 ищет делитель, если p−1 B-гладкая.
          Тест Ферма: aⁿ⁻¹ ≡ 1 (mod n) — отрицательный ответ доказывает составность.
          Критерий Поклингтона — достаточное условие простоты при разложении n−1.
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'pollard' ? ' active' : ''}`} onClick={() => setTab('pollard')}>
          Поллард p−1
        </button>
        <button type="button" className={`tab${tab === 'fermat' ? ' active' : ''}`} onClick={() => setTab('fermat')}>
          Тест Ферма
        </button>
        <button type="button" className={`tab${tab === 'pocklington' ? ' active' : ''}`} onClick={() => setTab('pocklington')}>
          Поклингтон
        </button>
      </div>

      {tab === 'pollard' && (
        <div className="card">
          <h3>Факторизация Полларда p−1</h3>
          {loading && <Loader text="Вычисление…" />}
          <div className="form-group">
            <label>n</label>
            <input className="mono" value={n} disabled={loading} onChange={(e) => setN(e.target.value)} />
          </div>
          <div className="form-row">
            <div className="form-group">
              <label>Граница B</label>
              <input type="number" min={2} value={b} disabled={loading} onChange={(e) => setB(Number(e.target.value))} />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={loading}
                onClick={() =>
                  run(async () => {
                    setPollardRes(await apiPost<PollardResult>('/api/nminus1/pollard', { n, b }))
                  })
                }
              >
                Запустить
              </button>
            </div>
          </div>
          <ErrorIsland message={error} />
          {pollardRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  {pollardRes.success ? 'Делитель найден' : 'Делитель не найден'}
                  <br />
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
          <h3>Тест Ферма</h3>
          {loading && <Loader text="Проверка…" />}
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
                    setFermatRes(await apiPost<PrimalityResult>('/api/nminus1/fermat', { n, a }))
                  })
                }
              >
                Проверить
              </button>
            </div>
          </div>
          <ErrorIsland message={error} />
          {fermatRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  {fermatRes.isPrime ? 'вероятно простое' : 'составное'}
                  {fermatRes.details && (
                    <>
                      <br />
                      {fermatRes.details}
                    </>
                  )}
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
          {loading && <Loader text="Проверка…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Пример: n = 31, n−1 = 30 = 2·3·5. Множители должны делить n−1, F = произведение &gt; √n.
          </p>
          <div className="form-group">
            <label>n</label>
            <input className="mono" value={pockN} disabled={loading} onChange={(e) => setPockN(e.target.value)} />
          </div>
          <div className="form-group">
            <label>Простые делители n−1 (через запятую, без повторов)</label>
            <input className="mono" value={factors} disabled={loading} onChange={(e) => setFactors(e.target.value)} />
          </div>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setPockRes(await apiPost<PrimalityResult>('/api/nminus1/pocklington', { n: pockN, factors }))
              })
            }
          >
            Проверить
          </button>
          <ErrorIsland message={error} />
          {pockRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  {pockRes.isPrime ? 'n простое (по критерию)' : 'не доказано / составное'}
                  {pockRes.details && (
                    <>
                      <br />
                      {pockRes.details}
                    </>
                  )}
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
