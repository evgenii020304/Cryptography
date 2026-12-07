import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'ops' | 'points' | 'ecdh' | 'attack'
type CurveParams = { p: string; a: string; b: string; gx: string; gy: string; n?: string }
type PointOpResult = { x?: string; y?: string; inf?: boolean; steps?: Step[] }
type ECDHResult = {
  alicePriv: string
  alicePubX: string
  alicePubY: string
  bobPriv: string
  bobPubX: string
  bobPubY: string
  sharedX: string
  sharedY: string
  steps?: Step[]
}
type PointsResult = { points: string[]; order: number; steps?: Step[] }
type AttackResult = { method: string; secret?: string; details?: string; steps?: Step[] }
type KeyPair = { curve: CurveParams; priv: string; pubX: string; pubY: string; steps?: Step[] }

const TOY_CURVE: CurveParams = { p: '23', a: '1', b: '1', gx: '1', gy: '7', n: '28' }

const MORE_ATTACKS = [
  { name: 'Pohlig–Hellman', desc: 'При гладком порядке группы ECDLP раскладывается на подгруппы.' },
  { name: 'MOV-атака', desc: 'Перенос ECDLP в мультипликативную группу через pairing.' },
  { name: 'Атака Smart', desc: 'Для аномальных кривых (#E = p) логарифм решается в p-адиках.' },
]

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

export default function EcPage() {
  const [tab, setTab] = useState<Tab>('ops')
  const [attackTab, setAttackTab] = useState<'bsgs' | 'rho' | 'invalid_curve' | 'more'>('bsgs')
  const [curve] = useState<CurveParams>(TOY_CURVE)
  const [p1x, setP1x] = useState('1')
  const [p1y, setP1y] = useState('7')
  const [p2x, setP2x] = useState('5')
  const [p2y, setP2y] = useState('4')
  const [k, setK] = useState('2')
  const [pointsRes, setPointsRes] = useState<PointsResult | null>(null)
  const [addRes, setAddRes] = useState<PointOpResult | null>(null)
  const [scalarRes, setScalarRes] = useState<PointOpResult | null>(null)
  const [ecdhRes, setEcdhRes] = useState<ECDHResult | null>(null)
  const [keys, setKeys] = useState<KeyPair | null>(null)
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
        <h2>Эллиптические кривые</h2>
        <p>
          Арифметика точек на кривой Вейерштрасса y² = x³ + ax + b (mod p)
          и протокол ECDH. Кривая из лекции: y² = x³ + x + 1 (mod 23), G = (1, 7).
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'ops' ? ' active' : ''}`} onClick={() => setTab('ops')}>
          Операции
        </button>
        <button type="button" className={`tab${tab === 'points' ? ' active' : ''}`} onClick={() => setTab('points')}>
          Точки
        </button>
        <button type="button" className={`tab${tab === 'ecdh' ? ' active' : ''}`} onClick={() => setTab('ecdh')}>
          ECDH
        </button>
        <button type="button" className={`tab${tab === 'attack' ? ' active' : ''}`} onClick={() => setTab('attack')}>
          Атаки
        </button>
      </div>

      {tab === 'ops' && (
        <div className="card">
          <h3>Сложение точек и скалярное умножение</h3>
          {loading && <Loader text="Вычисление…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Кривая: p = 23, a = 1, b = 1. Точки должны лежать на кривой.
          </p>
          <div className="form-row">
            <div className="form-group">
              <label>P.x</label>
              <input className="mono" value={p1x} disabled={loading} onChange={(e) => setP1x(e.target.value)} />
            </div>
            <div className="form-group">
              <label>P.y</label>
              <input className="mono" value={p1y} disabled={loading} onChange={(e) => setP1y(e.target.value)} />
            </div>
          </div>
          <div className="form-row">
            <div className="form-group">
              <label>Q.x</label>
              <input className="mono" value={p2x} disabled={loading} onChange={(e) => setP2x(e.target.value)} />
            </div>
            <div className="form-group">
              <label>Q.y</label>
              <input className="mono" value={p2y} disabled={loading} onChange={(e) => setP2y(e.target.value)} />
            </div>
          </div>
          <div className="form-row">
            <div className="form-group">
              <label>Скаляр k (для k·P)</label>
              <input className="mono" value={k} disabled={loading} onChange={(e) => setK(e.target.value)} />
            </div>
          </div>
          <div className="btn-group">
            <button
              className="btn btn-primary"
              disabled={loading}
              onClick={() =>
                run(async () => {
                  setAddRes(await apiPost<PointOpResult>('/api/ec/add', {
                    curve, x1: p1x, y1: p1y, x2: p2x, y2: p2y,
                  }))
                  setScalarRes(null)
                })
              }
            >
              P + Q
            </button>
            <button
              className="btn btn-secondary"
              disabled={loading}
              onClick={() =>
                run(async () => {
                  setScalarRes(await apiPost<PointOpResult>('/api/ec/scalar', {
                    curve, k, x1: p1x, y1: p1y,
                  }))
                  setAddRes(null)
                })
              }
            >
              k · P
            </button>
          </div>
          <ErrorIsland message={error} />
          {addRes && (
            <div className="island">
              <div className="island-title">P + Q</div>
              <div className="mono">
                {addRes.inf ? 'O' : `(${addRes.x}, ${addRes.y})`}
              </div>
            </div>
          )}
          {scalarRes && (
            <div className="island">
              <div className="island-title">{k} · P</div>
              <div className="mono">
                {scalarRes.inf ? 'O' : `(${scalarRes.x}, ${scalarRes.y})`}
              </div>
            </div>
          )}
          <StepsList steps={addRes?.steps || scalarRes?.steps} />
        </div>
      )}

      {tab === 'points' && (
        <div className="card">
          <h3>Поиск точек кривой</h3>
          {loading && <Loader text="Поиск точек…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Перебор x = 0…p−1, для каждого x ищем y: y² ≡ x³ + ax + b (mod p).
            Порядок группы #E = 1 + число найденных точек.
          </p>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setPointsRes(await apiPost<PointsResult>('/api/ec/points', { curve }))
              })
            }
          >
            Найти точки
          </button>
          <ErrorIsland message={error} />
          {pointsRes && (
            <>
              <div className="island">
                <div className="island-title">Порядок #E = {pointsRes.order}</div>
                <div className="mono" style={{ fontSize: 12 }}>
                  {pointsRes.points.join(', ')}
                </div>
              </div>
              <StepsList steps={pointsRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'ecdh' && (
        <div className="card">
          <h3>ECDH — обмен ключами</h3>
          {loading && <Loader text="Вычисление…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Алиса и Боб выбирают секреты, обмениваются открытыми точками и получают общий секрет S = (a·b)·G.
          </p>
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setEcdhRes(await apiPost<ECDHResult>('/api/ec/ecdh', { curve }))
              })
            }
          >
            Запустить ECDH
          </button>
          <ErrorIsland message={error} />
          {ecdhRes && (
            <>
              <div className="island">
                <div className="island-title">Результат</div>
                <div className="mono">
                  Алиса: a = {ecdhRes.alicePriv}, QA = ({ecdhRes.alicePubX}, {ecdhRes.alicePubY})
                  <br />
                  Боб: b = {ecdhRes.bobPriv}, QB = ({ecdhRes.bobPubX}, {ecdhRes.bobPubY})
                  <br />
                  Общий секрет S = ({ecdhRes.sharedX}, {ecdhRes.sharedY})
                </div>
              </div>
              <StepsList steps={ecdhRes.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'attack' && (
        <div className="card">
          <h3>Атаки на ECDLP</h3>
          {loading && <Loader text="Атака…" />}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Сначала сгенерируйте ключи (секрет d, открытый Q = d·G), затем атакуйте.
          </p>
          <button
            className="btn btn-secondary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setKeys(await apiPost<KeyPair>('/api/ec/generate', {}))
                setAttackRes(null)
              })
            }
          >
            Сгенерировать ключи
          </button>
          {keys && (
            <div className="island">
              <div className="island-title">Ключи</div>
              <div className="mono">
                d = {keys.priv}
                <br />
                Q = ({keys.pubX}, {keys.pubY})
              </div>
            </div>
          )}
          <div className="tabs" style={{ marginTop: 12 }}>
            <button type="button" className={`tab${attackTab === 'bsgs' ? ' active' : ''}`} onClick={() => { setAttackTab('bsgs'); setAttackRes(null) }}>
              BSGS
            </button>
            <button type="button" className={`tab${attackTab === 'rho' ? ' active' : ''}`} onClick={() => { setAttackTab('rho'); setAttackRes(null) }}>
              Rho
            </button>
            <button type="button" className={`tab${attackTab === 'invalid_curve' ? ' active' : ''}`} onClick={() => { setAttackTab('invalid_curve'); setAttackRes(null) }}>
              Invalid curve
            </button>
            <button type="button" className={`tab${attackTab === 'more' ? ' active' : ''}`} onClick={() => setAttackTab('more')}>
              Ещё
            </button>
          </div>
          {attackTab !== 'more' && (
            <button
              className="btn btn-primary"
              disabled={loading || !keys}
              onClick={() =>
                run(async () => {
                  if (!keys) return
                  setAttackRes(await apiPost<AttackResult>('/api/ec/attack', {
                    method: attackTab,
                    curve: keys.curve,
                    pubX: keys.pubX,
                    pubY: keys.pubY,
                  }))
                })
              }
            >
              Запустить атаку
            </button>
          )}
          {attackTab === 'more' && (
            <div>
              {MORE_ATTACKS.map((a) => (
                <div key={a.name} className="result">
                  <div className="result-label">{a.name}</div>
                  <div>{a.desc}</div>
                </div>
              ))}
            </div>
          )}
          <ErrorIsland message={error} />
          {attackRes && (
            <>
              <div className="island">
                <div className="island-title">Результат атаки</div>
                <div className="mono">
                  Метод: {attackRes.method}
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
