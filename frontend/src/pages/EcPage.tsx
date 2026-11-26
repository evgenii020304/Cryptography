import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto' | 'attack'
type CurveParams = { p: string; a: string; b: string; gx: string; gy: string; n?: string }
type KeyPair = { curve: CurveParams; priv: string; pubX: string; pubY: string; steps?: Step[] }
type EncryptResult = { c1x: string; c1y: string; c2x: string; c2y: string; mVal?: string; steps?: Step[] }
type DecryptResult = { plaintext?: string; mVal?: string; steps?: Step[] }
type AttackResult = { method: string; secret?: string; details?: string; steps?: Step[] }

const MORE_ATTACKS = [
  {
    name: 'Pohlig–Hellman',
    desc: 'При гладком порядке группы точек DLP раскладывается на подгруппы. Защита — простой большой порядок n точки G.',
  },
  {
    name: 'MOV-атака',
    desc: 'Перенос ECDLP в мультипликативную группу конечного поля через pairing. Опасна для сверхсингулярных кривых.',
  },
  {
    name: 'Атака Smart',
    desc: 'Для аномальных кривых (#E(F_p) = p) логарифм поднимается в p-адические числа и решается эффективно.',
  },
  {
    name: 'Side-channel',
    desc: 'Утечки по времени, питанию, EM при скалярном умножении. Защита — регулярные алгоритмы, маскирование.',
  },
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
  const [tab, setTab] = useState<Tab>('keys')
  const [attackTab, setAttackTab] = useState<'bsgs' | 'rho' | 'invalid_curve' | 'more'>('bsgs')
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('enc')
  const [cipher, setCipher] = useState<EncryptResult | null>(null)
  const [dec, setDec] = useState<DecryptResult | null>(null)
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
          EC-ElGamal: секрет d, открытый ключ Q = d·G на кривой y² = x³ + ax + b.
          Enc даёт пару точек (C₁, C₂). Учебная кривая малого порядка — для BSGS, Rho и invalid-curve.
        </p>
      </div>

      <div className="tabs">
        <button type="button" className={`tab${tab === 'keys' ? ' active' : ''}`} onClick={() => setTab('keys')}>
          Ключи
        </button>
        <button type="button" className={`tab${tab === 'crypto' ? ' active' : ''}`} onClick={() => setTab('crypto')}>
          Шифрование
        </button>
        <button type="button" className={`tab${tab === 'attack' ? ' active' : ''}`} onClick={() => setTab('attack')}>
          Атаки
        </button>
      </div>

      {tab === 'keys' && (
        <div className="card">
          <h3>Ключи</h3>
          {loading && <Loader text="Генерация…" />}
          <button
            className="btn btn-primary"
            disabled={loading}
            onClick={() =>
              run(async () => {
                setKeys(await apiPost<KeyPair>('/api/ec/generate', {}))
                setCipher(null)
                setAttackRes(null)
              })
            }
          >
            Сгенерировать
          </button>
          <ErrorIsland message={error} />
          {keys && (
            <>
              <div className="island">
                <div className="island-title">Параметры</div>
                <div className="form-row">
                  <div className="form-group">
                    <label>Кривая</label>
                    <input readOnly className="mono" value={`p=${keys.curve.p} a=${keys.curve.a} b=${keys.curve.b}`} />
                  </div>
                  <div className="form-group">
                    <label>G</label>
                    <input readOnly className="mono" value={`(${keys.curve.gx},${keys.curve.gy})`} />
                  </div>
                </div>
                <div className="form-row">
                  <div className="form-group">
                    <label>d</label>
                    <input readOnly className="mono" value={keys.priv} />
                  </div>
                  <div className="form-group">
                    <label>Q</label>
                    <input readOnly className="mono" value={`(${keys.pubX},${keys.pubY})`} />
                  </div>
                </div>
              </div>
              <StepsList steps={keys.steps} />
            </>
          )}
        </div>
      )}

      {tab === 'crypto' && (
        <div className="card">
          <h3>Шифрование и расшифрование</h3>
          {loading && <Loader text="Запрос…" />}
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала ключи.</p>}
          <div className="form-group">
            <label>Текст для шифрования</label>
            <input value={message} disabled={!keys || loading} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <div className="btn-group">
            <button
              className="btn btn-primary"
              disabled={!keys || loading}
              onClick={() =>
                run(async () => {
                  if (!keys) return
                  setAttackRes(null)
                  setCipher(
                    await apiPost<EncryptResult>('/api/ec/encrypt', {
                      message,
                      curve: keys.curve,
                      pubX: keys.pubX,
                      pubY: keys.pubY,
                    }),
                  )
                  setDec(null)
                })
              }
            >
              Зашифровать
            </button>
            <button
              className="btn btn-secondary"
              disabled={!keys || !cipher || loading}
              onClick={() =>
                run(async () => {
                  if (!keys || !cipher) return
                  setDec(
                    await apiPost<DecryptResult>('/api/ec/decrypt', {
                      c1x: cipher.c1x,
                      c1y: cipher.c1y,
                      c2x: cipher.c2x,
                      c2y: cipher.c2y,
                      curve: keys.curve,
                      priv: keys.priv,
                    }),
                  )
                })
              }
            >
              Расшифровать
            </button>
          </div>
          <ErrorIsland message={error} />
          {cipher && (
            <div className="island">
              <div className="island-title">Шифротекст</div>
              <div className="mono">
                C1=({cipher.c1x},{cipher.c1y}) C2=({cipher.c2x},{cipher.c2y})
                {cipher.mVal != null && ` m=${cipher.mVal}`}
              </div>
            </div>
          )}
          <StepsList steps={cipher?.steps} />
          {dec && (
            <div className="island">
              <div className="island-title">Результат</div>
              <div className="mono">{dec.mVal != null ? `m = ${dec.mVal}` : dec.plaintext}</div>
            </div>
          )}
          <StepsList steps={dec?.steps} />
        </div>
      )}

      {tab === 'attack' && (
        <div className="card">
          <h3>Атаки</h3>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 12 }}>
            Берём кривую и точку Q, полученные при генерации, и пытаемся восстановить секретный скаляр d
            (или показать проверку точки). Секрет d на сервер при атаке не отправляем.
          </p>
          <div className="tabs" style={{ marginBottom: 16 }}>
            <button type="button" className={`tab${attackTab === 'bsgs' ? ' active' : ''}`} onClick={() => { setAttackTab('bsgs'); setAttackRes(null) }}>
              BSGS
            </button>
            <button type="button" className={`tab${attackTab === 'rho' ? ' active' : ''}`} onClick={() => { setAttackTab('rho'); setAttackRes(null) }}>
              Pollard Rho
            </button>
            <button type="button" className={`tab${attackTab === 'invalid_curve' ? ' active' : ''}`} onClick={() => { setAttackTab('invalid_curve'); setAttackRes(null) }}>
              Invalid Curve
            </button>
            <button type="button" className={`tab${attackTab === 'more' ? ' active' : ''}`} onClick={() => setAttackTab('more')}>
              Ещё
            </button>
          </div>

          {attackTab === 'more' && (
            <div className="island">
              <div className="island-title">Другие атаки</div>
              {MORE_ATTACKS.map((x) => (
                <div key={x.name} className="result">
                  <div className="result-label">{x.name}</div>
                  <div>{x.desc}</div>
                </div>
              ))}
            </div>
          )}

          {attackTab !== 'more' && (
            <>
              {!keys && attackTab !== 'invalid_curve' && (
                <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте ключи.</p>
              )}
              {keys && (
                <div className="island">
                  <div className="island-title">Данные под атакой (из генерации)</div>
                  <div className="mono" style={{ fontSize: 12, lineHeight: 1.6 }}>
                    кривая: p={keys.curve.p}, a={keys.curve.a}, b={keys.curve.b}
                    <br />
                    G = ({keys.curve.gx}, {keys.curve.gy})
                    <br />
                    Q = ({keys.pubX}, {keys.pubY})
                    <br />
                    <span style={{ color: 'var(--ctp-overlay1)' }}>
                      (для сверки d = {keys.priv} — в запрос атаки не входит)
                    </span>
                  </div>
                </div>
              )}
              <button
                className="btn btn-danger"
                style={{ marginTop: 12 }}
                disabled={loading || (!keys && attackTab !== 'invalid_curve')}
                onClick={() =>
                  run(async () => {
                    setAttackRes(null)
                    const body =
                      attackTab === 'invalid_curve'
                        ? {
                            method: attackTab,
                            curve: keys?.curve ?? { p: '17', a: '2', b: '2', gx: '5', gy: '1' },
                            pubX: keys?.pubX ?? '0',
                            pubY: keys?.pubY ?? '0',
                          }
                        : {
                            method: attackTab,
                            curve: keys!.curve,
                            pubX: keys!.pubX,
                            pubY: keys!.pubY,
                          }
                    setAttackRes(await apiPost<AttackResult>('/api/ec/attack', body))
                  })
                }
              >
                Атаковать эти данные
              </button>
              <ErrorIsland message={error} />
              {attackRes && (
                <>
                  <div className="island">
                    <div className="island-title">Что удалось извлечь</div>
                    <div className="mono" style={{ lineHeight: 1.7 }}>
                      метод: {attackRes.method}
                      {attackRes.secret && (
                        <>
                          <br />
                          восстановлено d = {attackRes.secret}
                          {keys && (
                            <>
                              <br />
                              исходный d = {keys.priv}
                              <br />
                              совпало: {String(attackRes.secret) === String(keys.priv) ? 'да ✓' : 'нет'}
                            </>
                          )}
                        </>
                      )}
                      {attackRes.details && (
                        <>
                          <br />
                          {attackRes.details}
                        </>
                      )}
                    </div>
                  </div>
                  <StepsList steps={attackRes.steps} />
                </>
              )}
            </>
          )}
        </div>
      )}
    </div>
  )
}
