import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto' | 'attack'
type KeyPair = { p: string; g: string; x: string; y: string; steps?: Step[] }
type EncryptResult = { a: string; b: string; steps?: Step[] }
type DecryptResult = { plaintext: string; steps?: Step[] }
type AttackResult = { method: string; secret?: string; plaintext?: string; details?: string; steps?: Step[] }

const MORE_ATTACKS = [
  {
    name: 'Pohlig–Hellman',
    desc: 'Если порядок группы раскладывается на малые простые множители, дискретный логарифм сводится к логарифмам в подгруппах и собирается по CRT. Защита — простой большой порядок подгруппы.',
  },
  {
    name: 'Атака с малым порядком подгруппы',
    desc: 'При плохо выбранных p, g противник работает в маленькой подгруппе и быстрее находит секрет. Нужен safeprime и генератор полной группы / большой простой порядок.',
  },
  {
    name: 'Прямой перебор DLP',
    desc: 'При совсем малых p возможен полный перебор x. Неприменим к реальным размерам модуля (2048+ бит).',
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

export default function ElGamalPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [attackTab, setAttackTab] = useState<'bsgs' | 'rho' | 'nonce' | 'more'>('bsgs')
  const [bits, setBits] = useState(24)
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('enc')
  const [a, setA] = useState('')
  const [b, setB] = useState('')
  const [encSteps, setEncSteps] = useState<Step[]>()
  const [plain, setPlain] = useState('')
  const [decSteps, setDecSteps] = useState<Step[]>()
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
        <h2>Эль-Гамаль</h2>
        <p>
          Схема на дискретном логарифме в ℤₚ*. Открытый ключ (p, g, y = gˣ), секрет x.
          Enc: (a, b) = (gᵏ, m·yᵏ) — новый k на каждое сообщение. Атаки: BSGS, Pollard Rho, повтор k.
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
          <h3>Генерация ключей</h3>
          {loading && <Loader text="Генерация…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Размер p (бит)</label>
              <input type="number" min={16} max={48} value={bits} disabled={loading} onChange={(e) => setBits(Number(e.target.value))} />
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
                    setAttackRes(null)
                  })
                }
              >
                Сгенерировать
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>По умолчанию 24 бит — комфортно для BSGS/Rho; максимум 48.</p>
          <ErrorIsland message={error} />
          {keys && (
            <>
              <div className="island">
                <div className="island-title">Параметры</div>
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
                    <label>x</label>
                    <input readOnly className="mono" value={keys.x} />
                  </div>
                  <div className="form-group">
                    <label>y</label>
                    <input readOnly className="mono" value={keys.y} />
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
                  setAttackRes(null)
                  setPlain('')
                })
              }
            >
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
          <ErrorIsland message={error} />
          {a && (
            <div className="island">
              <div className="island-title">Шифротекст</div>
              <div className="form-row">
                <div className="form-group">
                  <label>a</label>
                  <input readOnly className="mono" value={a} />
                </div>
                <div className="form-group">
                  <label>b</label>
                  <input readOnly className="mono" value={b} />
                </div>
              </div>
            </div>
          )}
          <StepsList steps={encSteps} />
          {plain !== '' && (
            <div className="island">
              <div className="island-title">Текст</div>
              <div className="mono">{plain}</div>
            </div>
          )}
          <StepsList steps={decSteps} />
        </div>
      )}

      {tab === 'attack' && (
        <div className="card">
          <h3>Атаки</h3>
          <p style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 12 }}>
            Атакуем данные, которые уже получили на вкладках «Ключи» / «Шифрование»: открытый ключ
            (p, g, y) и при необходимости шифротекст (a, b). Цель — восстановить секрет без «честного» d.
          </p>
          <div className="tabs" style={{ marginBottom: 16 }}>
            <button type="button" className={`tab${attackTab === 'bsgs' ? ' active' : ''}`} onClick={() => { setAttackTab('bsgs'); setAttackRes(null) }}>
              BSGS
            </button>
            <button type="button" className={`tab${attackTab === 'rho' ? ' active' : ''}`} onClick={() => { setAttackTab('rho'); setAttackRes(null) }}>
              Pollard Rho
            </button>
            <button type="button" className={`tab${attackTab === 'nonce' ? ' active' : ''}`} onClick={() => { setAttackTab('nonce'); setAttackRes(null) }}>
              Повтор k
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
              {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте ключи (для BSGS/Rho лучше 20–32 бит).</p>}
              {keys && (
                <div className="island">
                  <div className="island-title">Данные под атакой (из генерации)</div>
                  <div className="mono" style={{ fontSize: 12, lineHeight: 1.6 }}>
                    p = {keys.p}
                    <br />
                    g = {keys.g}
                    <br />
                    y = {keys.y}
                    <br />
                    <span style={{ color: 'var(--ctp-overlay1)' }}>
                      (секрет x при атаке не передаём — его и ищем; для проверки x = {keys.x})
                    </span>
                    {attackTab === 'nonce' && (
                      <>
                        <br />
                        a = {a || '— (сначала зашифруйте сообщение)'}
                        <br />
                        b = {b || '—'}
                      </>
                    )}
                  </div>
                </div>
              )}
              <button
                className="btn btn-danger"
                style={{ marginTop: 12 }}
                disabled={loading || !keys || (attackTab === 'nonce' && !a)}
                onClick={() =>
                  run(async () => {
                    if (!keys) return
                    setAttackRes(null)
                    const data = await apiPost<AttackResult>('/api/elgamal/attack', {
                      method: attackTab,
                      p: keys.p,
                      g: keys.g,
                      y: keys.y,
                      a,
                      b,
                    })
                    setAttackRes(data)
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
                          восстановлено: {attackRes.secret}
                          {keys && (attackTab === 'bsgs' || attackTab === 'rho') && (
                            <>
                              <br />
                              исходный x: {keys.x}
                              <br />
                              совпало:{' '}
                              {attackRes.secret === keys.x ||
                              (() => {
                                try {
                                  return BigInt(attackRes.secret) === BigInt(keys.x)
                                } catch {
                                  return false
                                }
                              })()
                                ? 'да ✓'
                                : 'нет (проверьте bits / метод)'}
                            </>
                          )}
                        </>
                      )}
                      {attackRes.plaintext && (
                        <>
                          <br />
                          plaintext ≈ {attackRes.plaintext}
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
