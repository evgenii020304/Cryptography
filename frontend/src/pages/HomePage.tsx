import { Link } from 'react-router-dom'

const topics = [
  {
    path: '/rsa',
    num: 1,
    title: 'RSA',
    desc: 'Криптосистема RSA и алгоритмы атаки на систему',
    done: true,
  },
  {
    path: '/elgamal',
    num: 2,
    title: 'Эль-Гамаль',
    desc: 'Криптосистема Эль-Гамаля (дискретный логарифм)',
    done: true,
  },
  {
    path: '/ec',
    num: 3,
    title: 'Эллиптические кривые',
    desc: 'Криптосистема на эллиптических кривых (EC-ElGamal)',
    done: true,
  },
  {
    path: '/polynomial',
    num: 4,
    title: 'Многочлены',
    desc: 'Криптосистема с использованием многочленов',
    done: true,
  },
  {
    path: '/mersenne',
    num: 5,
    title: 'Числа Мерсена',
    desc: 'M_p = 2^p − 1, тест Люка–Лемера',
    done: false,
  },
  {
    path: '/nminus1',
    num: 6,
    title: '(n−1)-методы',
    desc: 'Поллард p−1, тест Ферма, признак Поклингтона',
    done: false,
  },
]

export default function HomePage() {
  return (
    <div className="content">
      <div className="card">
        <h2>Математические основы криптологии</h2>
        <p>
          Портфолио заданий по криптографическим методам. Backend — Go, Frontend —
          React + TypeScript. Выберите раздел ниже.
        </p>
      </div>

      <div className="topic-list">
        {topics.map((t) => (
          <Link key={t.path} to={t.path} className={`topic-link${t.done ? ' done' : ''}`}>
            <div className="topic-num">{t.num}</div>
            <div className="topic-body">
              <div className="topic-title">{t.title}</div>
              <div className="topic-desc">{t.desc}</div>
            </div>
            <div className="topic-status">
              <span className={`badge ${t.done ? 'badge-ready' : 'badge-soon'}`}>
                {t.done ? 'Готово' : 'TODO (Go)'}
              </span>
              <span className={`check ${t.done ? 'yes' : 'no'}`}>
                {t.done ? '✓' : '–'}
              </span>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
