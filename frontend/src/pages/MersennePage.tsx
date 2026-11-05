import { useState } from 'react'
import { apiPost, apiGet } from '../utils/api'

type Step = { title: string; detail: string }
type NumberResult = { p: number; value: string; bits: number; steps?: Step[] }
type PrimalityResult = { p: number; isPrime: boolean; method: string; value?: string; details?: string; steps?: Step[] }
type ListResult = { exponents: number[]; note: string; steps?: Step[] }
type Tab = 'compute' | 'lucas' | 'known'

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
          Числа вида M_p = 2^p − 1 изучаются со времён Марена Мерсена. Если M_p простое, то
          показатель p тоже должен быть простым; обратное неверно. Для проверки простоты M_p
          при простом p применяют детерминированный тест Люка–Лемера: последовательность
          s₀ = 4, sᵢ₊₁ = sᵢ² − 2 mod M_p, и M_p простое тогда и только тогда, когда s_(p−2) ≡ 0.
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
          <h3>Вычисление M_p</h3>
          {loading && <Loader text="Вычисление…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Показатель p</label>
              <input type="number" min={2} max={4096} value={p} disabled={loading} onChange={(e) => setP(Number(e.target.value))} />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={loading}
                onClick={() =>
                  run(async () => {
                    setNumberRes(await apiPost<NumberResult>('/api/mersenne/compute', { p }))
                  })
                }
              >
                Вычислить
              </button>
            </div>
          </div>
          <ErrorIsland message={error} />
          {numberRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="form-row">
                  <div className="form-group">
                    <label>M_p</label>
                    <textarea readOnly className="mono" rows={3} value={numberRes.value} />
                  </div>
                  <div className="form-group">
                    <label>Бит</label>
                    <input readOnly className="mono" value={String(numberRes.bits)} />
                  </div>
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
          {loading && <Loader text="Тест…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Показатель p</label>
              <input type="number" min={2} max={1024} value={p} disabled={loading} onChange={(e) => setP(Number(e.target.value))} />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={loading}
                onClick={() =>
                  run(async () => {
                    setPrimeRes(await apiPost<PrimalityResult>('/api/mersenne/lucas-lehmer', { p }))
                  })
                }
              >
                Проверить
              </button>
            </div>
          </div>
          <ErrorIsland message={error} />
          {primeRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  {primeRes.isPrime ? 'M_p простое' : 'M_p составное / тест не пройден'}
                  {primeRes.details && (
                    <>
                      <br />
                      {primeRes.details}
                    </>
                  )}
                  {primeRes.value && (
                    <>
                      <br />
                      M_p = {primeRes.value}
                    </>
                  )}
                </div>
              </div>
              <StepsList steps={primeRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'known' && (
        <div className="card">
          <h3>Известные показатели</h3>
          {loading && <Loader text="Загрузка…" />}
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setListRes(await apiGet<ListResult>('/api/mersenne/known'))
              })
            }
          >
            Загрузить список
          </button>
          <ErrorIsland message={error} />
          {listRes && (
            <>
              <div className="island">
                <div className="island-title">Показатели p</div>
                <div className="mono">{listRes.exponents?.join(', ')}</div>
                {listRes.note && <p style={{ marginTop: 10, color: 'var(--text-muted)', fontSize: 13 }}>{listRes.note}</p>}
              </div>
              <StepsList steps={listRes.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
