import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'info' | 'ops' | 'div' | 'attack'
type LectureResult = { poly?: number[]; degree?: number; weight?: number; monic?: boolean; text?: string; steps?: Step[] }
type AttackResult = { method: string; found?: boolean; secret?: string; details?: string; steps?: Step[] }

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

export default function PolynomialPage() {
  const [tab, setTab] = useState<Tab>('info')
  const [q, setQ] = useState(5)
  const [a, setA] = useState('1,2,1')
  const [b, setB] = useState('1,1')
  const [res, setRes] = useState<LectureResult | null>(null)
  const [attackRes, setAttackRes] = useState<AttackResult | null>(null)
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
        <h2>Многочлены</h2>
        <p>
          Операции в кольце F[x]: степень, вес, нормированность, сложение, умножение,
          деление с остатком, НОД и обратный многочлен (по лекции).
          Коэффициенты вводятся через запятую, младшая степень первой.
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'info' ? ' active' : ''}`} onClick={() => setTab('info')}>
          Степень
        </button>
        <button type="button" className={`tab${tab === 'ops' ? ' active' : ''}`} onClick={() => setTab('ops')}>
          Сложение / умножение
        </button>
        <button type="button" className={`tab${tab === 'div' ? ' active' : ''}`} onClick={() => setTab('div')}>
          Деление / НОД
        </button>
        <button type="button" className={`tab${tab === 'attack' ? ' active' : ''}`} onClick={() => setTab('attack')}>
          Атаки
        </button>
      </div>

      <div className="card">
        {loading && <Loader text="Вычисление…" />}
        <div className="form-row">
          <div className="form-group">
            <label>Модуль q</label>
            <input type="number" value={q} min={2} disabled={loading} onChange={(e) => setQ(Number(e.target.value))} />
          </div>
          <div className="form-group">
            <label>f(x) — коэффициенты</label>
            <input className="mono" value={a} disabled={loading} onChange={(e) => setA(e.target.value)} />
          </div>
          {(tab === 'ops' || tab === 'div') && (
            <div className="form-group">
              <label>g(x) — коэффициенты</label>
              <input className="mono" value={b} disabled={loading} onChange={(e) => setB(e.target.value)} />
            </div>
          )}
        </div>

        <div className="btn-group">
          {tab === 'info' && (
            <button className="btn btn-primary" disabled={loading} onClick={() => run(async () => {
              setRes(await apiPost<LectureResult>('/api/polynomial/degree', { a, q }))
            })}>
              Степень / вес
            </button>
          )}
          {tab === 'ops' && (
            <>
              <button className="btn btn-primary" disabled={loading} onClick={() => run(async () => {
                setRes(await apiPost<LectureResult>('/api/polynomial/add', { a, b, q }))
              })}>
                f + g
              </button>
              <button className="btn btn-secondary" disabled={loading} onClick={() => run(async () => {
                setRes(await apiPost<LectureResult>('/api/polynomial/mul', { a, b, q }))
              })}>
                f · g
              </button>
            </>
          )}
          {tab === 'div' && (
            <>
              <button className="btn btn-primary" disabled={loading} onClick={() => run(async () => {
                setRes(await apiPost<LectureResult>('/api/polynomial/div', { a, b, q }))
              })}>
                f = q·g + r
              </button>
              <button className="btn btn-secondary" disabled={loading} onClick={() => run(async () => {
                setRes(await apiPost<LectureResult>('/api/polynomial/gcd', { a, b, q }))
              })}>
                НОД
              </button>
              <button className="btn btn-secondary" disabled={loading} onClick={() => run(async () => {
                setRes(await apiPost<LectureResult>('/api/polynomial/inverse', { a, b, q }))
              })}>
                f⁻¹ mod g
              </button>
            </>
          )}
        </div>

        <ErrorIsland message={error} />
        {res && (
          <div className="island">
            <div className="island-title">Результат</div>
            <div className="mono">{res.text}</div>
          </div>
        )}
        <StepsList steps={res?.steps} />
      </div>

      {tab === 'attack' && (
        <div className="card">
          <h3>Атаки на NTRU-подобную схему</h3>
          {loading && <Loader text="Атака…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Сначала сгенерируйте ключи и зашифруйте сообщение на вкладке «Сложение / умножение» не требуется —
            здесь отдельный поток: генерация → шифрование → атака.
          </p>
          <button
            className="btn btn-secondary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                const kp = await apiPost<{ n: number; q: number; f: number[]; h: number[] }>(
                  '/api/polynomial/generate',
                  { n: 7, q: 151 },
                )
                const enc = await apiPost<{ cipher: number[] }>(
                  '/api/polynomial/encrypt',
                  { message: 'A', n: kp.n, q: kp.q, h: kp.h },
                )
                setAttackRes(await apiPost<AttackResult>('/api/polynomial/attack', {
                  method: 'brute_r', n: kp.n, q: kp.q, h: kp.h, cipher: enc.cipher, f: kp.f,
                }))
              })
            }
          >
            Перебор r (n=7)
          </button>
          <ErrorIsland message={error} />
          {attackRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  Метод: {attackRes.method}
                  {attackRes.found !== undefined && <><br />Найдено: {String(attackRes.found)}</>}
                  {attackRes.secret && <><br />Секрет: {attackRes.secret}</>}
                  {attackRes.details && <><br />{attackRes.details}</>}
                </div>
              </div>
              <StepsList steps={attackRes.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
