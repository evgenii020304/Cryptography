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
type LucasResult = {
  n: string
  isPrime: boolean
  method: string
  p?: string
  q?: string
  details?: string
  steps?: Step[]
}
type Tab = 'pollard' | 'lucas'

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

export default function NPlusOnePage() {
  const [tab, setTab] = useState<Tab>('lucas')
  // Пример: n = 31, n+1 = 32 = 2^5, F = 2 > √31 ≈ 5.57? Wait, 2 < 5.57, better example.
  // n = 17, n+1 = 18 = 2·3², but we take distinct primes "2,3", F=6 > √17≈4.1
  const [n, setN] = useState('17')
  const [b, setB] = useState(20)
  const [factors, setFactors] = useState('2,3')
  const [pollardRes, setPollardRes] = useState<PollardResult | null>(null)
  const [lucasRes, setLucasRes] = useState<LucasResult | null>(null)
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
        <h2>(n+1)-методы</h2>
        <p>
          Методы, связанные со структурой n+1 и последовательностями Люка.
          Поллард p+1 ищет делитель, если p+1 B-гладкая.
          Критерий Люка — достаточное условие простоты при известном разложении n+1:
          ищутся параметры P, Q такие, что U<sub>n+1</sub> ≡ 0 (mod n) и дополнительные условия по делителям.
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'pollard' ? ' active' : ''}`} onClick={() => setTab('pollard')}>
          Поллард p+1
        </button>
        <button type="button" className={`tab${tab === 'lucas' ? ' active' : ''}`} onClick={() => setTab('lucas')}>
          Тест Люка (n+1)
        </button>
      </div>

      {tab === 'pollard' && (
        <div className="card">
          <h3>Факторизация Полларда p+1</h3>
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
                    setPollardRes(await apiPost<PollardResult>('/api/nplus1/pollard', { n, b }))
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

      {tab === 'lucas' && (
        <div className="card">
          <h3>Признак Люка (n+1)</h3>
          {loading && <Loader text="Проверка…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Пример: n = 17, n+1 = 18 = 2·3². Укажите различные простые делители: 2,3.
            Произведение F должно быть больше √n.
          </p>
          <div className="form-group">
            <label>n</label>
            <input className="mono" value={n} disabled={loading} onChange={(e) => setN(e.target.value)} />
          </div>
          <div className="form-group">
            <label>Простые делители n+1 (через запятую, без повторов)</label>
            <input className="mono" value={factors} disabled={loading} onChange={(e) => setFactors(e.target.value)} />
          </div>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setLucasRes(await apiPost<LucasResult>('/api/nplus1/lucas', { n, factors }))
              })
            }
          >
            Проверить
          </button>
          <ErrorIsland message={error} />
          {lucasRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  {lucasRes.isPrime ? 'простое' : 'не доказано / составное'}
                  {lucasRes.p && (
                    <>
                      <br />
                      P = {lucasRes.p}, Q = {lucasRes.q}
                    </>
                  )}
                  {lucasRes.details && (
                    <>
                      <br />
                      {lucasRes.details}
                    </>
                  )}
                </div>
              </div>
              <StepsList steps={lucasRes.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
