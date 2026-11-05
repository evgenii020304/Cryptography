import { useState } from 'react'
import { apiPost } from '../utils/api'
import type { RsaKeyPair, RsaEncryptResponse, RsaDecryptResponse, RsaAttackResponse } from '../types'

type Step = { title: string; detail: string }
type KeyPairWithSteps = RsaKeyPair & { steps?: Step[]; phi?: string }
type EncryptWithSteps = RsaEncryptResponse & { steps?: Step[] }
type DecryptWithSteps = RsaDecryptResponse & { steps?: Step[] }
type AttackWithSteps = RsaAttackResponse & {
  steps?: Step[]
  p?: string
  q?: string
  d?: string
  details?: string
}
type Tab = 'keys' | 'crypto' | 'attack'

function StepsList({ steps }: { steps?: Step[] }) {
  if (!steps?.length) return null
  return (
    <div className="island">
      <div className="island-title">Ход решения</div>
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

export default function RsaPage() {
  const [tab, setTab] = useState<Tab>('keys')
  const [bits, setBits] = useState(64)
  const [keys, setKeys] = useState<KeyPairWithSteps | null>(null)
  const [message, setMessage] = useState('Hello RSA')
  const [ciphertext, setCiphertext] = useState('')
  const [plaintext, setPlaintext] = useState('')
  const [encryptSteps, setEncryptSteps] = useState<Step[] | undefined>()
  const [decryptSteps, setDecryptSteps] = useState<Step[] | undefined>()
  const [attackMethod, setAttackMethod] = useState('factor')
  const [attackResult, setAttackResult] = useState<AttackWithSteps | null>(null)
  const [genError, setGenError] = useState<string | null>(null)
  const [cryptoError, setCryptoError] = useState<string | null>(null)
  const [attackError, setAttackError] = useState<string | null>(null)
  const [loadingAction, setLoadingAction] = useState<string | null>(null)

  async function run<T>(action: string, setErr: (m: string | null) => void, fn: () => Promise<T>) {
    setErr(null)
    setLoadingAction(action)
    try {
      return await fn()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Ошибка')
      return null
    } finally {
      setLoadingAction(null)
    }
  }

  const busy = !!loadingAction

  return (
    <div className="content wide">
      <div className="card">
        <h2>RSA</h2>
        <p>
          Классическая асимметричная криптосистема Ривеста–Шамира–Адлемана. Открытый ключ
          (n, e) строится из двух больших простых p и q: n = p·q. Шифрование c = m^e mod n,
          расшифрование m = c^d mod n, где d — обратная к e по модулю φ(n). Стойкость
          опирается на сложность факторизации n. В разделе также разобраны учебные атаки
          на слабые параметры: пробное деление, метод Ферма, малый e и атака Винера.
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
          {loadingAction === 'generate' && <Loader text="Генерация пары ключей…" />}
          <div className="form-row">
            <div className="form-group">
              <label>Размер n (бит)</label>
              <input
                type="number"
                value={bits}
                min={20}
                max={512}
                disabled={busy}
                onChange={(e) => setBits(Number(e.target.value))}
              />
            </div>
            <div className="form-group">
              <label>&nbsp;</label>
              <button
                className="btn btn-primary"
                style={{ width: '100%' }}
                disabled={busy}
                onClick={() =>
                  run('generate', setGenError, async () => {
                    const data = await apiPost<KeyPairWithSteps>('/api/rsa/generate', { bits })
                    setKeys(data)
                    setCiphertext('')
                    setPlaintext('')
                    setEncryptSteps(undefined)
                    setDecryptSteps(undefined)
                    setAttackResult(null)
                    return data
                  })
                }
              >
                {loadingAction === 'generate' && <span className="spinner" />}
                Сгенерировать
              </button>
            </div>
          </div>
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Для атак удобны 32–48 бит, для демонстрации шифрования — 128 и выше.
          </p>
          <ErrorIsland message={genError} />
          {keys && (
            <>
              <div className="island">
                <div className="island-title">Сгенерированные параметры</div>
                <div className="form-row">
                  <div className="form-group">
                    <label>n</label>
                    <input readOnly className="mono" value={keys.n} />
                  </div>
                  <div className="form-group">
                    <label>e</label>
                    <input readOnly className="mono" value={keys.e} />
                  </div>
                </div>
                <div className="form-row">
                  <div className="form-group">
                    <label>d</label>
                    <input readOnly className="mono" value={keys.d} />
                  </div>
                  <div className="form-group">
                    <label>φ(n)</label>
                    <input readOnly className="mono" value={keys.phi ?? ''} />
                  </div>
                </div>
                <div className="form-row">
                  <div className="form-group">
                    <label>p</label>
                    <input readOnly className="mono" value={keys.p ?? ''} />
                  </div>
                  <div className="form-group">
                    <label>q</label>
                    <input readOnly className="mono" value={keys.q ?? ''} />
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
          {(loadingAction === 'encrypt' || loadingAction === 'decrypt') && (
            <Loader text={loadingAction === 'encrypt' ? 'Шифрование…' : 'Расшифрование…'} />
          )}
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Сначала сгенерируйте ключи.</p>}
          <div className="form-group">
            <label>Сообщение</label>
            <input value={message} disabled={busy || !keys} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <div className="btn-group">
            <button
              className="btn btn-primary"
              disabled={busy || !keys}
              onClick={() =>
                run('encrypt', setCryptoError, async () => {
                  if (!keys) throw new Error('Нет ключей')
                  const data = await apiPost<EncryptWithSteps>('/api/rsa/encrypt', {
                    message,
                    n: keys.n,
                    e: keys.e,
                  })
                  setCiphertext(data.ciphertext)
                  setEncryptSteps(data.steps)
                  setPlaintext('')
                  setDecryptSteps(undefined)
                  return data
                })
              }
            >
              {loadingAction === 'encrypt' && <span className="spinner" />}
              Зашифровать
            </button>
            <button
              className="btn btn-secondary"
              disabled={busy || !keys || !ciphertext}
              onClick={() =>
                run('decrypt', setCryptoError, async () => {
                  if (!keys) throw new Error('Нет ключей')
                  const data = await apiPost<DecryptWithSteps>('/api/rsa/decrypt', {
                    ciphertext,
                    n: keys.n,
                    d: keys.d,
                  })
                  setPlaintext(data.plaintext)
                  setDecryptSteps(data.steps)
                  return data
                })
              }
            >
              {loadingAction === 'decrypt' && <span className="spinner" />}
              Расшифровать
            </button>
          </div>
          <ErrorIsland message={cryptoError} />
          {ciphertext && (
            <div className="island">
              <div className="island-title">Шифротекст</div>
              <div className="form-group">
                <label>c</label>
                <textarea readOnly className="mono" rows={3} value={ciphertext} />
              </div>
            </div>
          )}
          <StepsList steps={encryptSteps} />
          {plaintext !== '' && (
            <div className="island">
              <div className="island-title">Расшифрованный текст</div>
              <div className="mono">{plaintext}</div>
            </div>
          )}
          <StepsList steps={decryptSteps} />
        </div>
      )}

      {tab === 'attack' && (
        <div className="card">
          <h3>Атаки на RSA</h3>
          {loadingAction === 'attack' && <Loader text="Выполняется атака…" />}
          {!keys && <p style={{ color: 'var(--text-muted)' }}>Нужны ключи (лучше 32–48 бит).</p>}
          <div className="form-group">
            <label>Метод</label>
            <select value={attackMethod} disabled={busy} onChange={(e) => setAttackMethod(e.target.value)}>
              <option value="factor">Пробное деление</option>
              <option value="fermat">Метод Ферма</option>
              <option value="small_e">Малый e</option>
              <option value="wiener">Атака Винера</option>
            </select>
          </div>
          <button
            className="btn btn-danger"
            disabled={busy || !keys}
            onClick={() =>
              run('attack', setAttackError, async () => {
                if (!keys) throw new Error('Нет ключей')
                setAttackResult(null)
                const data = await apiPost<AttackWithSteps>('/api/rsa/attack', {
                  n: keys.n,
                  e: keys.e,
                  ciphertext,
                  method: attackMethod,
                })
                setAttackResult(data)
                return data
              })
            }
          >
            {loadingAction === 'attack' && <span className="spinner" />}
            Запустить атаку
          </button>
          <ErrorIsland message={attackError} />
          {attackResult && (
            <>
              <div className="island">
                <div className="island-title">Результат атаки</div>
                <div className="mono">
                  method = {attackResult.method}
                  {attackResult.details && (
                    <>
                      <br />
                      {attackResult.details}
                    </>
                  )}
                  {attackResult.p && (
                    <>
                      <br />
                      p = {attackResult.p}
                      <br />
                      q = {attackResult.q}
                      <br />
                      d = {attackResult.d}
                    </>
                  )}
                  {attackResult.plaintext && (
                    <>
                      <br />
                      plaintext = {attackResult.plaintext}
                    </>
                  )}
                </div>
              </div>
              <StepsList steps={attackResult.steps} />
            </>
          )}
        </div>
      )}
    </div>
  )
}
