import { Link } from 'react-router-dom'

const topics = [
  {
    path: '/rsa',
    num: 1,
    title: 'RSA',
    desc: 'Асимметричное шифрование: n = p·q, c = mᵉ mod n. Стойкость — на сложности факторизации.',
  },
  {
    path: '/elgamal',
    num: 2,
    title: 'Эль-Гамаль',
    desc: 'Шифрование в группе ℤₚ*: (a, b) = (gᵏ, m·yᵏ). Стойкость — дискретный логарифм.',
  },
  {
    path: '/ec',
    num: 3,
    title: 'Эллиптические кривые',
    desc: 'Арифметика точек на кривой Вейерштрасса (пример из лекций: y² = x³ + x + 1 mod 23) и протокол ECDH. Стойкость — ECDLP.',
  },
  {
    path: '/polynomial',
    num: 4,
    title: 'Многочлены',
    desc: 'Операции в кольце F[x]: степень, сложение, умножение, деление, НОД, обратный многочлен.',
  },
  {
    path: '/mersenne',
    num: 5,
    title: 'Числа Мерсена',
    desc: 'Mₚ = 2ᵖ − 1 и тест Люка–Лемера: эффективная проверка простоты чисел специального вида.',
  },
  {
    path: '/nplus1',
    num: 6,
    title: '(n+1)-методы',
    desc: 'Поллард p+1 и критерий Люка на последовательностях U_k, V_k — факторизация и доказательство простоты при разложении n+1.',
  },
]

export default function HomePage() {
  return (
    <div className="content">
      <div className="card">
        <h2>Математические основы криптологии</h2>
        <p>
          Интерактивная лабораторная: генерация ключей, шифрование и разбор шагов для
          классических криптосистем и теоретико-числовых методов. Backend — Go, интерфейс — React.
        </p>
      </div>

      <div className="topic-list">
        {topics.map((t) => (
          <Link key={t.path} to={t.path} className="topic-link">
            <div className="topic-num">{t.num}</div>
            <div className="topic-body">
              <div className="topic-title">{t.title}</div>
              <div className="topic-desc">{t.desc}</div>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
