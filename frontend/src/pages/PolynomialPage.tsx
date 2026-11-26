import { useState } from 'react'
import { apiPost } from '../utils/api'

type Step = { title: string; detail: string }
type Tab = 'keys' | 'crypto' | 'attack'
type KeyPair = { n: number; q: number; f: number[]; h: number[]; steps?: Step[] }
type EncryptResult = { cipher: number[]; steps?: Step[] }
type DecryptResult = { coeffs: number[]; plaintext?: string; steps?: Step[] }
type AttackResult = { method: string; found?: boolean; secret?: string; details?: string; steps?: Step[] }

const MORE_ATTACKS = [
  {
    name: 'Gröbner Basis',
    desc: 'Сведение системы полиномиальных уравнений к базису Грёбнера. Мощный, но дорогой инструмент алгебраического криптоанализа.',
  },
  {
    name: 'XL-атака',
    desc: 'Уравнения умножают на мономы, расширяя систему до разрешимой линейной. Применяется к многочленным схемам подписи/шифрования.',
  },
  {
    name: 'MinRank',
    desc: 'Поиск матрицы малого ранга, связанной с секретным ключом (типично для HFE-подобных конструкций).',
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

export default function PolynomialPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [attackTab, setAttackTab] = useState<'brute_r' | 'linearization' | 'differential' | 'more'>('brute_r')
  const [n, setN] = useState(15)
  const [q, setQ] = useState(281)
  const [keys, setKeys] = useState<KeyPair | null>(null)
  const [message, setMessage] = useState('enc')
  const [cipher, setCipher] = useState<number[] | null>(null)
  const [encSteps, setEncSteps] = useState<Step[]>()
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
          <h2>Многочлены</h2>
          <p>
            NTRU-подобная схема в ℤ_q[x]/(xⁿ − 1): открытый ключ h = 3·g·f⁻¹, секрет f.
            Enc: c = r·h + m; расшифрование — a = f·c, центрирование и a mod 3. Атаки: перебор r, линеаризация, дифференциал.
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
              <h3>Параметры</h3>
              {loading && <Loader text="Генерация…" />}
              <div className="form-row">
                <div className="form-group">
                  <label>n</label>
                  <input type="number" min={2} max={24} value={n} disabled={loading} onChange={(e) => setN(Number(e.target.value))} />
                </div>
                <div className="form-group">
                  <label>q</label>
                  <input type="number" min={3} value={q} disabled={loading} onChange={(e) => setQ(Number(e.target.value))} />
                </div>
              </div>
              <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                q — простое, q &gt; 18n+4 (при n = 11 подойдёт 257). Ёмкость ≈ n·log₂3 бит;
                при n = 15 помещается текст «enc» (~3 байта). Для перебора r берите n ≤ 10.
              </p>
              <button
                  className="btn btn-primary"
                  disabled={loading}
                  onClick={() =>
                      run(async () => {
                        setKeys(await apiPost<KeyPair>('/api/polynomial/generate', { n, q }))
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
                      <div className="form-group">
                        <label>f</label>
                        <input readOnly className="mono" value={keys.f.join(', ')} />
                      </div>
                      <div className="form-group">
                        <label>h</label>
                        <input readOnly className="mono" value={keys.h.join(', ')} />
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
              {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала параметры.</p>}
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
                          const data = await apiPost<EncryptResult>('/api/polynomial/encrypt', {
                            message,
                            n: keys.n,
                            q: keys.q,
                            h: keys.h,
                          })
                          setCipher(data.cipher)
                          setAttackRes(null)
                          setEncSteps(data.steps)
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
                              await apiPost<DecryptResult>('/api/polynomial/decrypt', {
                                cipher,
                                n: keys.n,
                                q: keys.q,
                                f: keys.f,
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
                    <div className="island-title">cipher</div>
                    <div className="mono">{cipher.join(', ')}</div>
                  </div>
              )}
              <StepsList steps={encSteps} />
              {dec && (
                  <div className="island">
                    <div className="island-title">Результат</div>
                    <div className="mono">{dec.plaintext}</div>
                  </div>
              )}
              <StepsList steps={dec?.steps} />
            </div>
        )}

        {tab === 'attack' && (
            <div className="card">
              <h3>Атаки</h3>
              <p style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 12 }}>
                Атакуем открытый h и шифротекст c, полученные на предыдущих вкладках (секрет f в запрос
                brute_r / linearization не обязателен — ищем структуру сообщения/шума).
              </p>
              <div className="tabs" style={{ marginBottom: 16 }}>
                <button type="button" className={`tab${attackTab === 'brute_r' ? ' active' : ''}`} onClick={() => { setAttackTab('brute_r'); setAttackRes(null) }}>
                  Перебор r
                </button>
                <button type="button" className={`tab${attackTab === 'linearization' ? ' active' : ''}`} onClick={() => { setAttackTab('linearization'); setAttackRes(null) }}>
                  Линеаризация
                </button>
                <button type="button" className={`tab${attackTab === 'differential' ? ' active' : ''}`} onClick={() => { setAttackTab('differential'); setAttackRes(null) }}>
                  Дифференц.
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
                    {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте параметры.</p>}
                    {keys && (
                        <div className="island">
                          <div className="island-title">Данные под атакой</div>
                          <div className="mono" style={{ fontSize: 12, lineHeight: 1.6 }}>
                            n = {keys.n}, q = {keys.q}
                            <br />
                            h = [{keys.h.join(', ')}]
                            <br />
                            c = [{cipher ? cipher.join(', ') : '— сначала зашифруйте на вкладке «Шифрование»'}]
                            <br />
                            <span style={{ color: 'var(--ctp-overlay1)' }}>f (секрет, для справки) = [{keys.f.join(', ')}]</span>
                          </div>
                        </div>
                    )}
                    <button
                        className="btn btn-danger"
                        style={{ marginTop: 12 }}
                        disabled={loading || !keys || (attackTab === 'brute_r' && !cipher)}
                        onClick={() =>
                            run(async () => {
                              if (!keys) return
                              setAttackRes(null)
                              setAttackRes(
                                  await apiPost<AttackResult>('/api/polynomial/attack', {
                                    method: attackTab,
                                    n: keys.n,
                                    q: keys.q,
                                    h: keys.h,
                                    cipher: cipher ?? [],
                                    f: keys.f,
                                  }),
                              )
                            })
                        }
                    >
                      Атаковать эти данные
                    </button>
                    <ErrorIsland message={error} />
                    {attackRes && (
                        <>
                          <div className="island">
                            <div className="island-title">
                              {attackRes.found ? 'Результат: НАЙДЕНО' : 'Результат: НЕ НАЙДЕНО'}
                            </div>
                            <div className="mono" style={{ lineHeight: 1.7 }}>
                              метод: {attackRes.method}
                              <br />
                              статус: {attackRes.found ? 'данные восстановлены' : 'данные не восстановлены'}
                              {attackRes.secret && (
                                  <>
                                    <br />
                                    восстановлено: {attackRes.secret}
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
